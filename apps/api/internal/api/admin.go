package api

import (
	"encoding/json"
	"net/http"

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
		ID          string   `json:"id"`
		Reason      string   `json:"reason"`
		Detail      *string  `json:"detail"`
		CreatedAt   string   `json:"created_at"`
		SourceURL   string   `json:"source_url"`
		Name        string   `json:"name"`
		BrandSlug   *string  `json:"brand_slug"`
		PriceINR    *float64 `json:"price_inr"`
		PricePMG    *float64 `json:"price_per_mg"`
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
func (h *Handler) ApproveReview(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var rawProductID string
	err := h.DB.QueryRow(r.Context(), `
		UPDATE review_queue SET status='approved', reviewed_at=now()
		WHERE id=$1 AND status='pending'
		RETURNING raw_product_id`, id,
	).Scan(&rawProductID)
	if err != nil {
		Error(w, http.StatusNotFound, "item not found or already reviewed")
		return
	}

	// Update compliance status and enqueue dedup
	_, _ = h.DB.Exec(r.Context(),
		`UPDATE raw_products SET compliance_status='passed' WHERE id=$1`, rawProductID)

	if _, err := h.River.Insert(r.Context(), jobs.DedupArgs{RawProductID: rawProductID}, nil); err != nil {
		Error(w, http.StatusInternalServerError, "approved but failed to enqueue dedup")
		return
	}

	JSON(w, http.StatusOK, map[string]string{"status": "approved"})
}

// RejectReview handles POST /admin/review-queue/{id}/reject
func (h *Handler) RejectReview(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var rawProductID string
	err := h.DB.QueryRow(r.Context(), `
		UPDATE review_queue SET status='rejected', reviewed_at=now()
		WHERE id=$1 AND status='pending'
		RETURNING raw_product_id`, id,
	).Scan(&rawProductID)
	if err != nil {
		Error(w, http.StatusNotFound, "item not found or already reviewed")
		return
	}

	_, _ = h.DB.Exec(r.Context(),
		`UPDATE raw_products SET compliance_status='blocked' WHERE id=$1`, rawProductID)

	JSON(w, http.StatusOK, map[string]string{"status": "rejected"})
}
