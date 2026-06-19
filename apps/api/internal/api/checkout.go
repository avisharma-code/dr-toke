package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type CheckoutRequest struct {
	ListingID     string `json:"listing_id"`
	PagePath      string `json:"page_path,omitempty"`      // where the click came from
	FilterContext string `json:"filter_context,omitempty"` // active filters, for analytics
}

type CheckoutResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

// InitiateCheckout handles POST /api/checkout/initiate
// Issues a purchase token, records a (privacy-preserving) click event, and
// returns the affiliate (or source) URL to redirect to.
func (h *Handler) InitiateCheckout(w http.ResponseWriter, r *http.Request) {
	var req CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.ListingID == "" {
		Error(w, http.StatusBadRequest, "listing_id required")
		return
	}
	if _, err := uuid.Parse(req.ListingID); err != nil {
		Error(w, http.StatusBadRequest, "listing_id must be a valid UUID")
		return
	}

	// Resolve the listing → cluster + redirect target (affiliate URL preferred).
	var clusterID, redirect string
	err := h.DB.QueryRow(r.Context(), `
		SELECT pc.id::text, COALESCE(pl.affiliate_url, pl.source_url)
		FROM product_listings pl
		JOIN product_clusters pc ON pc.id = pl.cluster_id
		WHERE pl.id = $1`, req.ListingID,
	).Scan(&clusterID, &redirect)
	if err != nil {
		Error(w, http.StatusNotFound, "listing not found")
		return
	}

	// Generate token: 32 random bytes → hex string. Store only the SHA-256 hash.
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		Error(w, http.StatusInternalServerError, "failed to generate token")
		return
	}
	token := hex.EncodeToString(raw)
	hashBytes := sha256.Sum256(raw)
	tokenHash := hex.EncodeToString(hashBytes[:])

	if _, err := h.DB.Exec(r.Context(),
		`INSERT INTO purchase_tokens (token_hash, cluster_id, listing_id) VALUES ($1, $2, $3)`,
		tokenHash, clusterID, req.ListingID,
	); err != nil {
		Error(w, http.StatusInternalServerError, "failed to issue token")
		return
	}

	// Record the click (no IP, no user agent, no account — just listing + time).
	// Best-effort: a failed analytics insert must not break the user's checkout.
	_, _ = h.DB.Exec(r.Context(), `
		INSERT INTO click_events (listing_id, cluster_id, brand_slug, source_slug, page_path, filter_context, token_issued)
		SELECT pl.id, pl.cluster_id, b.slug, pl.source_slug, $2, $3, true
		FROM product_listings pl
		JOIN product_clusters pc ON pc.id = pl.cluster_id
		JOIN brands b ON b.id = pc.brand_id
		WHERE pl.id = $1`,
		req.ListingID, nullIfEmpty(req.PagePath), nullIfEmpty(req.FilterContext),
	)

	JSON(w, http.StatusOK, CheckoutResponse{
		Token:       token,
		RedirectURL: redirect,
	})
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
