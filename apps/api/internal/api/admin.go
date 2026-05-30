package api

import (
	"net/http"
)

// TriggerScrape handles POST /admin/scrape/trigger
func (h *Handler) TriggerScrape(w http.ResponseWriter, r *http.Request) {
	// TODO: enqueue ScrapeJob via River
	JSON(w, http.StatusAccepted, map[string]string{"status": "queued"})
}

// ListReviewQueue handles GET /admin/review-queue
func (h *Handler) ListReviewQueue(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]any{"items": []any{}, "total": 0})
}

// ApproveReview handles POST /admin/review-queue/{id}/approve
func (h *Handler) ApproveReview(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]string{"status": "approved"})
}

// RejectReview handles POST /admin/review-queue/{id}/reject
func (h *Handler) RejectReview(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]string{"status": "rejected"})
}
