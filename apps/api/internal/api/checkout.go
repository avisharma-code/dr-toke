package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

type CheckoutRequest struct {
	ListingID string `json:"listing_id"`
}

type CheckoutResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

// InitiateCheckout handles POST /api/checkout/initiate
// Issues a purchase token and returns the affiliate (or source) URL to redirect to.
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

	// Generate token: 32 random bytes → hex string
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		Error(w, http.StatusInternalServerError, "failed to generate token")
		return
	}
	token := hex.EncodeToString(raw)
	hash := sha256.Sum256(raw)
	tokenHash := hex.EncodeToString(hash[:])
	_ = tokenHash

	// TODO:
	// 1. Look up listing by req.ListingID → get affiliate_url or source_url
	// 2. Store { token_hash, cluster_id, listing_id } in purchase_tokens
	// 3. Return token + redirect URL

	JSON(w, http.StatusOK, CheckoutResponse{
		Token:       token,
		RedirectURL: "", // populated once DB queries exist
	})
}
