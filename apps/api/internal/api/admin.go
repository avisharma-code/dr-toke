package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/riverqueue/river"

	"github.com/dr-toke/api/internal/jobs"
)

type triggerScrapeRequest struct {
	Source string `json:"source"`
	Type   string `json:"type"`
	URL    string `json:"url,omitempty"`
}

// Reprocess handles POST /admin/reprocess
// Re-runs the pipeline (normalise → compliance → dedup → best_deal) on all
// already-scraped raw_products. Use after changing normalisation logic to
// apply fixes without re-scraping every source.
func (h *Handler) Reprocess(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `SELECT id::text FROM raw_products`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}

	enqueued := 0
	for _, id := range ids {
		if _, err := h.River.Insert(r.Context(), jobs.NormaliseArgs{RawProductID: id}, nil); err == nil {
			enqueued++
		}
	}

	JSON(w, http.StatusAccepted, map[string]any{
		"status":   "reprocessing",
		"enqueued": enqueued,
	})
}

// PruneOrphans handles POST /admin/prune-orphans
// Hides clusters whose fingerprint is no longer referenced by ANY raw product.
// These accumulate when extraction changes alter fingerprints (or when a
// product's only raw is blocked) and carry stale categories/prices — exactly
// the rows behind "impossible" category combos lingering in the catalogue.
// Hidden (in_stock=false), not deleted: review_queue rows reference clusters
// without CASCADE, and hiding is reversible.
func (h *Handler) PruneOrphans(w http.ResponseWriter, r *http.Request) {
	tag, err := h.DB.Exec(r.Context(), `
		UPDATE product_clusters pc
		SET in_stock = false, updated_at = now()
		WHERE pc.in_stock = true
		  AND NOT EXISTS (
		      SELECT 1 FROM raw_products rp WHERE rp.norm_fingerprint = pc.fingerprint
		  )`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "prune failed")
		return
	}
	JSON(w, http.StatusOK, map[string]any{
		"status": "pruned",
		"hidden": tag.RowsAffected(),
	})
}

// TriggerScrape handles POST /admin/scrape/trigger
func (h *Handler) TriggerScrape(w http.ResponseWriter, r *http.Request) {
	var req triggerScrapeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.Source == "" {
		req.Source = "itshemp"
	}
	if req.Type == "" {
		req.Type = "full"
	}

	result, err := h.River.Insert(r.Context(), jobs.ScrapeArgs{
		Source: req.Source,
		Type:   req.Type,
		URL:    req.URL,
	}, &river.InsertOpts{Queue: "scrape"})
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to enqueue job")
		return
	}

	JSON(w, http.StatusAccepted, map[string]any{
		"status": "queued",
		"job_id": result.Job.ID,
		"source": req.Source,
	})
}

// ListReviewQueue handles GET /admin/review-queue
func (h *Handler) ListReviewQueue(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT
			rq.id, rq.reason, rq.reason_detail, rq.created_at,
			rp.source_url, rp.raw_name, rp.norm_brand_slug,
			rp.norm_price_inr, rp.norm_price_per_mg
		FROM review_queue rq
		JOIN raw_products rp ON rp.id = rq.raw_product_id
		WHERE rq.status = 'pending'
		ORDER BY rq.created_at ASC
		LIMIT 100`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	type item struct {
		ID        string   `json:"id"`
		Reason    string   `json:"reason"`
		Detail    *string  `json:"detail"`
		CreatedAt string   `json:"created_at"`
		SourceURL string   `json:"source_url"`
		Name      string   `json:"name"`
		BrandSlug *string  `json:"brand_slug"`
		PriceINR  *float64 `json:"price_inr"`
		PricePMG  *float64 `json:"price_per_mg"`
	}

	items := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(
			&it.ID, &it.Reason, &it.Detail, &it.CreatedAt,
			&it.SourceURL, &it.Name, &it.BrandSlug,
			&it.PriceINR, &it.PricePMG,
		); err == nil {
			items = append(items, it)
		}
	}

	JSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

// ApproveReview handles POST /admin/review-queue/{id}/approve
// When the item was queued as unknown_brand, all other pending items for the
// same brand are approved too (you verified the brand once, not per-product).
func (h *Handler) ApproveReview(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var rawProductID, reason string
	var brandSlug *string
	err := h.DB.QueryRow(r.Context(), `
		UPDATE review_queue rq SET status='approved', reviewed_at=now()
		FROM raw_products rp
		WHERE rq.id=$1 AND rq.status='pending' AND rp.id = rq.raw_product_id
		RETURNING rq.raw_product_id, rq.reason::text, rp.norm_brand_slug`, id,
	).Scan(&rawProductID, &reason, &brandSlug)
	if err != nil {
		Error(w, http.StatusNotFound, "item not found or already reviewed")
		return
	}

	approved := 0
	if h.passAndDedup(r, rawProductID) {
		approved++
	}

	// Cascade for unknown_brand: clear the rest of this brand's pending queue.
	if reason == "unknown_brand" && brandSlug != nil && *brandSlug != "" {
		rows, qErr := h.DB.Query(r.Context(), `
			UPDATE review_queue rq SET status='approved', reviewed_at=now()
			FROM raw_products rp
			WHERE rq.status='pending' AND rq.reason='unknown_brand'
			  AND rp.id = rq.raw_product_id AND rp.norm_brand_slug = $1
			  AND rq.id <> $2
			RETURNING rq.raw_product_id`, *brandSlug, id)
		if qErr == nil {
			defer rows.Close()
			var ids []string
			for rows.Next() {
				var rid string
				if rows.Scan(&rid) == nil {
					ids = append(ids, rid)
				}
			}
			rows.Close()
			for _, rid := range ids {
				if h.passAndDedup(r, rid) {
					approved++
				}
			}
		}
	}

	JSON(w, http.StatusOK, map[string]any{"status": "approved", "approved_count": approved})
}

// passAndDedup marks a raw product compliant and enqueues dedup. Returns true on success.
func (h *Handler) passAndDedup(r *http.Request, rawProductID string) bool {
	if _, err := h.DB.Exec(r.Context(),
		`UPDATE raw_products SET compliance_status='passed' WHERE id=$1`, rawProductID); err != nil {
		return false
	}
	_, err := h.River.Insert(r.Context(), jobs.DedupArgs{RawProductID: rawProductID}, nil)
	return err == nil
}

// RejectReview handles POST /admin/review-queue/{id}/reject
// Optional body: {"reason": "..."} recorded as an audit note. Per-product only.
func (h *Handler) RejectReview(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body) // body is optional

	var rawProductID string
	err := h.DB.QueryRow(r.Context(), `
		UPDATE review_queue SET status='rejected', reviewed_at=now(),
			reason_detail = COALESCE(NULLIF($2,''), reason_detail)
		WHERE id=$1 AND status='pending'
		RETURNING raw_product_id`, id, body.Reason,
	).Scan(&rawProductID)
	if err != nil {
		Error(w, http.StatusNotFound, "item not found or already reviewed")
		return
	}

	_, _ = h.DB.Exec(r.Context(),
		`UPDATE raw_products SET compliance_status='blocked' WHERE id=$1`, rawProductID)

	JSON(w, http.StatusOK, map[string]string{"status": "rejected"})
}

// RejectBrand handles POST /admin/review-queue/{id}/reject-brand
// Rejects every pending item from the same brand in one action. Does not delete
// the brand row (it just stays unapproved).
func (h *Handler) RejectBrand(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	// Resolve the brand slug of the referenced item.
	var brandSlug *string
	err := h.DB.QueryRow(r.Context(), `
		SELECT rp.norm_brand_slug
		FROM review_queue rq JOIN raw_products rp ON rp.id = rq.raw_product_id
		WHERE rq.id = $1`, id,
	).Scan(&brandSlug)
	if err != nil || brandSlug == nil || *brandSlug == "" {
		Error(w, http.StatusNotFound, "item or brand not found")
		return
	}

	rows, err := h.DB.Query(r.Context(), `
		UPDATE review_queue rq SET status='rejected', reviewed_at=now(),
			reason_detail = COALESCE(NULLIF($2,''), reason_detail)
		FROM raw_products rp
		WHERE rq.status='pending' AND rp.id = rq.raw_product_id AND rp.norm_brand_slug = $1
		RETURNING rq.raw_product_id`, *brandSlug, body.Reason)
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not reject brand")
		return
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var rid string
		if rows.Scan(&rid) == nil {
			ids = append(ids, rid)
		}
	}
	rows.Close()
	for _, rid := range ids {
		_, _ = h.DB.Exec(r.Context(), `UPDATE raw_products SET compliance_status='blocked' WHERE id=$1`, rid)
	}

	JSON(w, http.StatusOK, map[string]any{
		"status": "brand_rejected", "brand_slug": *brandSlug, "rejected_count": len(ids),
	})
}

// ClickAnalytics handles GET /admin/analytics/clicks
// Query params: brand_slug, source_slug, days (default 30).
func (h *Handler) ClickAnalytics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	days := intParam(q.Get("days"), 30)
	if days > 365 {
		days = 365
	}

	args := []any{days}
	filter := ""
	if v := q.Get("brand_slug"); v != "" {
		args = append(args, v)
		filter += " AND brand_slug = $" + itoa(len(args))
	}
	if v := q.Get("source_slug"); v != "" {
		args = append(args, v)
		filter += " AND source_slug = $" + itoa(len(args))
	}
	window := "clicked_at > now() - ($1::int * interval '1 day')"

	// Totals
	var totalClicks, withToken int
	_ = h.DB.QueryRow(r.Context(),
		`SELECT COUNT(*), COUNT(*) FILTER (WHERE token_issued) FROM click_events WHERE `+window+filter, args...,
	).Scan(&totalClicks, &withToken)

	byBrand := h.aggClicks(r, `
		SELECT brand_slug, COUNT(*), COUNT(*) FILTER (WHERE token_issued)
		FROM click_events WHERE `+window+filter+`
		GROUP BY brand_slug ORDER BY COUNT(*) DESC LIMIT 10`, args, true)

	bySource := h.aggClicks(r, `
		SELECT source_slug, COUNT(*), 0
		FROM click_events WHERE `+window+filter+`
		GROUP BY source_slug ORDER BY COUNT(*) DESC`, args, false)

	byDay := h.aggClicks(r, `
		SELECT to_char(date_trunc('day', clicked_at), 'YYYY-MM-DD'), COUNT(*), 0
		FROM click_events WHERE `+window+filter+`
		GROUP BY 1 ORDER BY 1 ASC`, args, false)

	JSON(w, http.StatusOK, map[string]any{
		"total_clicks": totalClicks,
		"with_token":   withToken,
		"by_brand":     byBrand,
		"by_source":    bySource,
		"by_day":       byDay,
		"days":         days,
	})
}

type clickAgg struct {
	Key       string  `json:"key"`
	Clicks    int     `json:"clicks"`
	TokenRate float64 `json:"token_rate,omitempty"`
}

func (h *Handler) aggClicks(r *http.Request, sql string, args []any, withRate bool) []clickAgg {
	out := []clickAgg{}
	rows, err := h.DB.Query(r.Context(), sql, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var a clickAgg
		var tokens int
		if err := rows.Scan(&a.Key, &a.Clicks, &tokens); err != nil {
			continue
		}
		if withRate && a.Clicks > 0 {
			a.TokenRate = float64(tokens) / float64(a.Clicks)
		}
		out = append(out, a)
	}
	return out
}

func itoa(n int) string { return strconv.Itoa(n) }
