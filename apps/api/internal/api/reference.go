package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/dr-toke/api/internal/jobs"
)

// Reference content (states, ROA methods, aggregators) used to be hardcoded in
// the frontend. It now lives in the DB and self-corrects: a periodic job checks
// every external link and re-derives aggregator counts, and rows expose a
// `stale` flag when their last_verified is older than verify_interval_days.
// See internal/jobs/reference_health.go and migration 026.

// linkBroken mirrors jobs.linkBrokenThreshold for the public read path: a link
// that has failed this many consecutive checks is withheld from the public API.
const linkBroken = 3

// ── States ───────────────────────────────────────────────────────────────────

type State struct {
	Slug         string  `json:"slug"`
	Name         string  `json:"name"`
	Status       string  `json:"status"`
	BhangShops   string  `json:"bhang_shops"`
	Detail       string  `json:"detail"`
	ExciseURL    *string `json:"excise_url,omitempty"`
	Notes        *string `json:"notes,omitempty"`
	Featured     bool    `json:"featured"`
	LastVerified string  `json:"last_verified"`
	Stale        bool    `json:"stale"`
}

// ListStates handles GET /api/states.
// A broken excise link is withheld (NULL-ed) so we never send users to a 404;
// the card still renders. `stale` tells the frontend the legal data is overdue
// for re-verification.
func (h *Handler) ListStates(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT
			slug, name, status, bhang_shops, detail,
			CASE WHEN link_failures >= $1 THEN NULL ELSE excise_url END AS excise_url,
			notes, featured,
			to_char(last_verified, 'YYYY-MM-DD'),
			(last_verified + (verify_interval_days || ' days')::interval) < now() AS stale
		FROM states
		ORDER BY featured DESC, display_order ASC, name ASC`, linkBroken)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	states := []State{}
	for rows.Next() {
		var s State
		if err := rows.Scan(
			&s.Slug, &s.Name, &s.Status, &s.BhangShops, &s.Detail,
			&s.ExciseURL, &s.Notes, &s.Featured, &s.LastVerified, &s.Stale,
		); err == nil {
			states = append(states, s)
		}
	}

	JSON(w, http.StatusOK, map[string]any{"states": states})
}

// ── Routes of administration ────────────────────────────────────────────────

type ROAMethod struct {
	Slug            string   `json:"slug"`
	Method          string   `json:"method"`
	Onset           string   `json:"onset"`
	Duration        string   `json:"duration"`
	Bioavailability string   `json:"bioavailability"`
	Pros            []string `json:"pros"`
	Cons            []string `json:"cons"`
	BestFor         []string `json:"best_for"`
	WarningNote     *string  `json:"warning_note,omitempty"`
	LastVerified    string   `json:"last_verified"`
}

// ListROA handles GET /api/roa.
func (h *Handler) ListROA(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT slug, method, onset, duration, bioavailability,
		       pros, cons, best_for, warning_note,
		       to_char(last_verified, 'YYYY-MM-DD')
		FROM roa_methods
		ORDER BY display_order ASC`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	methods := []ROAMethod{}
	for rows.Next() {
		var m ROAMethod
		if err := rows.Scan(
			&m.Slug, &m.Method, &m.Onset, &m.Duration, &m.Bioavailability,
			&m.Pros, &m.Cons, &m.BestFor, &m.WarningNote, &m.LastVerified,
		); err == nil {
			if m.Pros == nil {
				m.Pros = []string{}
			}
			if m.Cons == nil {
				m.Cons = []string{}
			}
			if m.BestFor == nil {
				m.BestFor = []string{}
			}
			methods = append(methods, m)
		}
	}

	JSON(w, http.StatusOK, map[string]any{"methods": methods})
}

// ── Aggregators ──────────────────────────────────────────────────────────────

type Aggregator struct {
	Slug         string  `json:"slug"`
	Name         string  `json:"name"`
	URL          string  `json:"url"`
	Description  string  `json:"description"`
	BrandCount   *string `json:"brand_count,omitempty"`
	ProductCount *string `json:"product_count,omitempty"`
	LastVerified string  `json:"last_verified"`
	Stale        bool    `json:"stale"`
}

// ListAggregators handles GET /api/aggregators.
// Inactive or repeatedly-broken marketplaces drop off automatically — the
// public list self-heals as links die. Counts are the live values derived from
// our own catalogue when available, falling back to the curated label.
func (h *Handler) ListAggregators(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT
			slug, name, url, description,
			COALESCE(NULLIF(derived_brand_count, 0)::text,   brand_count_label)   AS brand_count,
			COALESCE(NULLIF(derived_product_count, 0)::text, product_count_label) AS product_count,
			to_char(last_verified, 'YYYY-MM-DD'),
			(last_verified + (verify_interval_days || ' days')::interval) < now() AS stale
		FROM aggregators
		WHERE active = true AND link_failures < $1
		ORDER BY featured DESC, display_order ASC, name ASC`, linkBroken)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	aggs := []Aggregator{}
	for rows.Next() {
		var a Aggregator
		if err := rows.Scan(
			&a.Slug, &a.Name, &a.URL, &a.Description,
			&a.BrandCount, &a.ProductCount, &a.LastVerified, &a.Stale,
		); err == nil {
			aggs = append(aggs, a)
		}
	}

	JSON(w, http.StatusOK, map[string]any{"aggregators": aggs})
}

// ── Admin: health + re-verification ──────────────────────────────────────────

// ReferenceHealth handles GET /admin/reference/health — the analyst "to-fix"
// queue: every reference row whose link is broken or whose verification is
// stale, plus a summary. This is the self-correction surface that mirrors the
// catalogue's review_queue.
func (h *Handler) ReferenceHealth(w http.ResponseWriter, r *http.Request) {
	type healthRow struct {
		Kind          string  `json:"kind"` // "state" | "aggregator"
		Slug          string  `json:"slug"`
		Name          string  `json:"name"`
		LinkStatus    string  `json:"link_status"`
		LinkFailures  int     `json:"link_failures"`
		LinkCheckedAt *string `json:"link_checked_at,omitempty"`
		LastVerified  string  `json:"last_verified"`
		Stale         bool    `json:"stale"`
		Broken        bool    `json:"broken"`
	}

	rows, err := h.DB.Query(r.Context(), `
		SELECT kind, slug, name, link_status, link_failures,
		       to_char(link_checked_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		       to_char(last_verified, 'YYYY-MM-DD'), stale, broken
		FROM (
			SELECT 'state' AS kind, slug, name, link_status, link_failures, link_checked_at,
			       last_verified,
			       (last_verified + (verify_interval_days || ' days')::interval) < now() AS stale,
			       (link_failures >= $1) AS broken
			FROM states
			UNION ALL
			SELECT 'aggregator' AS kind, slug, name, link_status, link_failures, link_checked_at,
			       last_verified,
			       (last_verified + (verify_interval_days || ' days')::interval) < now() AS stale,
			       (link_failures >= $1) AS broken
			FROM aggregators
		) u
		WHERE stale OR broken
		ORDER BY broken DESC, stale DESC, kind, name`, linkBroken)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	items := []healthRow{}
	brokenN, staleN := 0, 0
	for rows.Next() {
		var hr healthRow
		if rows.Scan(
			&hr.Kind, &hr.Slug, &hr.Name, &hr.LinkStatus, &hr.LinkFailures,
			&hr.LinkCheckedAt, &hr.LastVerified, &hr.Stale, &hr.Broken,
		) == nil {
			if hr.Broken {
				brokenN++
			}
			if hr.Stale {
				staleN++
			}
			items = append(items, hr)
		}
	}

	JSON(w, http.StatusOK, map[string]any{
		"items":        items,
		"broken_count": brokenN,
		"stale_count":  staleN,
		"needs_action": len(items),
		"note":         "Re-verify via POST /admin/states/{slug} or /admin/aggregators/{slug}; that bumps last_verified and re-queues a link check.",
	})
}

// RecheckReference handles POST /admin/reference/recheck — run the health sweep
// now instead of waiting for the 12h tick.
func (h *Handler) RecheckReference(w http.ResponseWriter, r *http.Request) {
	if _, err := h.River.Insert(r.Context(), jobs.ReferenceHealthArgs{}, nil); err != nil {
		Error(w, http.StatusInternalServerError, "enqueue failed")
		return
	}
	JSON(w, http.StatusAccepted, map[string]string{"status": "queued", "job": "reference_health"})
}

// VerifyState handles POST /admin/states/{slug} — an analyst confirming the
// legal data is still accurate. Bumps last_verified (clearing the stale flag)
// and resets the link health so the next sweep re-checks any updated URL.
// All body fields are optional; provided fields are updated.
func (h *Handler) VerifyState(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var req struct {
		Status     *string `json:"status"`
		BhangShops *string `json:"bhang_shops"`
		Detail     *string `json:"detail"`
		Notes      *string `json:"notes"`
		ExciseURL  *string `json:"excise_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.Status != nil && !validLegalStatus(*req.Status) {
		Error(w, http.StatusBadRequest, "invalid status")
		return
	}

	tag, err := h.DB.Exec(r.Context(), `
		UPDATE states SET
			status        = COALESCE($2, status),
			bhang_shops   = COALESCE($3, bhang_shops),
			detail        = COALESCE($4, detail),
			notes         = COALESCE($5, notes),
			excise_url    = COALESCE($6, excise_url),
			last_verified = CURRENT_DATE,
			link_status   = CASE WHEN $6 IS NOT NULL THEN 'unknown' ELSE link_status END,
			link_failures = CASE WHEN $6 IS NOT NULL THEN 0 ELSE link_failures END,
			updated_at    = now()
		WHERE slug = $1`,
		slug, req.Status, req.BhangShops, req.Detail, req.Notes, nullPtr(req.ExciseURL))
	if err != nil || tag.RowsAffected() == 0 {
		Error(w, http.StatusNotFound, "state not found")
		return
	}

	JSON(w, http.StatusOK, map[string]string{"status": "verified", "slug": slug})
}

// VerifyAggregator handles POST /admin/aggregators/{slug}. Same contract as
// VerifyState: confirm/update an aggregator and bump its verification.
func (h *Handler) VerifyAggregator(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var req struct {
		URL               *string `json:"url"`
		Description       *string `json:"description"`
		Active            *bool   `json:"active"`
		BrandCountLabel   *string `json:"brand_count_label"`
		ProductCountLabel *string `json:"product_count_label"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}

	tag, err := h.DB.Exec(r.Context(), `
		UPDATE aggregators SET
			url                 = COALESCE($2, url),
			description         = COALESCE($3, description),
			active              = COALESCE($4, active),
			brand_count_label   = COALESCE($5, brand_count_label),
			product_count_label = COALESCE($6, product_count_label),
			last_verified       = CURRENT_DATE,
			link_status         = CASE WHEN $2 IS NOT NULL THEN 'unknown' ELSE link_status END,
			link_failures       = CASE WHEN $2 IS NOT NULL THEN 0 ELSE link_failures END,
			updated_at          = now()
		WHERE slug = $1`,
		slug, nullPtr(req.URL), req.Description, req.Active,
		req.BrandCountLabel, req.ProductCountLabel)
	if err != nil || tag.RowsAffected() == 0 {
		Error(w, http.StatusNotFound, "aggregator not found")
		return
	}

	JSON(w, http.StatusOK, map[string]string{"status": "verified", "slug": slug})
}

func validLegalStatus(s string) bool {
	switch s {
	case "legal", "tolerated", "grey", "limited", "illegal":
		return true
	default:
		return false
	}
}

// nullPtr maps an optional string body field to a SQL parameter: a nil or empty
// pointer becomes NULL (so COALESCE keeps the existing value), otherwise the
// trimmed string. Used for partial updates on verify endpoints.
func nullPtr(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}
