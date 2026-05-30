package api

import (
	"net/http"
)

// ListProducts handles GET /api/products
// Query params: category, extract, carrier, brand, sort, page, limit
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	// TODO: implement with sqlc queries once generate runs
	JSON(w, http.StatusOK, map[string]any{
		"products": []any{},
		"total":    0,
		"page":     1,
	})
}

// GetProduct handles GET /api/products/{id}
func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusNotImplemented, map[string]string{"error": "not implemented yet"})
}

// NewProducts handles GET /api/products/new
func (h *Handler) NewProducts(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]any{
		"products": []any{},
	})
}
