package api

import (
	"net/http"
)

// ListBrands handles GET /api/brands
func (h *Handler) ListBrands(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]any{
		"brands": []any{},
	})
}

// GetBrand handles GET /api/brands/{slug}
func (h *Handler) GetBrand(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusNotImplemented, map[string]string{"error": "not implemented yet"})
}
