package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/dr-toke/api/internal/api/middleware"
	"github.com/dr-toke/api/internal/auth"
)

const accessTTL = 15 * time.Minute

var handleRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,24}$`)

type credentials struct {
	Handle   string `json:"handle"`
	Password string `json:"password"`
}

type authResponse struct {
	AccountID    string `json:"account_id"`
	Handle       string `json:"handle"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// Register handles POST /api/auth/register
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if !handleRe.MatchString(c.Handle) {
		Error(w, http.StatusBadRequest, "handle must be 3–24 chars, letters/numbers/underscore only")
		return
	}
	if len(c.Password) < 8 {
		Error(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	hash, err := auth.HashPassword(c.Password)
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not create account")
		return
	}

	var accountID string
	err = h.DB.QueryRow(r.Context(),
		`INSERT INTO accounts (handle, password_hash) VALUES ($1, $2) RETURNING id::text`,
		c.Handle, hash,
	).Scan(&accountID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			Error(w, http.StatusConflict, "handle already taken")
			return
		}
		Error(w, http.StatusInternalServerError, "could not create account")
		return
	}

	h.issueAndRespond(w, r, accountID, c.Handle, http.StatusCreated)
}

// Login handles POST /api/auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}

	var accountID, handle, hash string
	var banned bool
	err := h.DB.QueryRow(r.Context(),
		`SELECT id::text, handle, password_hash, banned FROM accounts WHERE handle_lower = lower($1)`,
		c.Handle,
	).Scan(&accountID, &handle, &hash, &banned)
	if err != nil {
		// Verify against a dummy hash anyway to blunt timing-based user enumeration.
		_, _ = auth.VerifyPassword("$argon2id$v=19$m=65536,t=2,p=4$YWJjZGVmZ2hpamtsbW5vcA$"+
			"3hHxv0Ve3xLB1mYf0r1Z9o8m3JzZ0o7s2lq9b2c3d4e", c.Password)
		Error(w, http.StatusUnauthorized, "invalid handle or password")
		return
	}

	ok, err := auth.VerifyPassword(hash, c.Password)
	if err != nil || !ok {
		Error(w, http.StatusUnauthorized, "invalid handle or password")
		return
	}
	if banned {
		Error(w, http.StatusForbidden, "account suspended")
		return
	}

	_, _ = h.DB.Exec(r.Context(), `UPDATE accounts SET last_seen_at = now() WHERE id = $1`, accountID)
	h.issueAndRespond(w, r, accountID, handle, http.StatusOK)
}

// RefreshToken handles POST /api/auth/refresh — rotates the token pair.
func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		Error(w, http.StatusBadRequest, "refresh_token required")
		return
	}
	tokenHash := sha256Hex(req.RefreshToken)

	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not refresh")
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck

	var tokenID, accountID, handle string
	var banned bool
	err = tx.QueryRow(r.Context(), `
		SELECT rt.id::text, a.id::text, a.handle, a.banned
		FROM refresh_tokens rt
		JOIN accounts a ON a.id = rt.account_id
		WHERE rt.token_hash = $1 AND rt.revoked = false AND rt.expires_at > now()`,
		tokenHash,
	).Scan(&tokenID, &accountID, &handle, &banned)
	if err != nil {
		Error(w, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	}
	if banned {
		Error(w, http.StatusForbidden, "account suspended")
		return
	}

	// Rotate: revoke the presented token, issue a fresh pair.
	if _, err := tx.Exec(r.Context(), `UPDATE refresh_tokens SET revoked = true WHERE id = $1`, tokenID); err != nil {
		Error(w, http.StatusInternalServerError, "could not refresh")
		return
	}

	access, refresh, err := h.mintTokensTx(r, tx, accountID, handle)
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not refresh")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		Error(w, http.StatusInternalServerError, "could not refresh")
		return
	}

	JSON(w, http.StatusOK, authResponse{
		AccountID: accountID, Handle: handle, AccessToken: access, RefreshToken: refresh,
	})
}

// Logout handles POST /api/auth/logout — revokes one refresh token.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		Error(w, http.StatusBadRequest, "refresh_token required")
		return
	}
	_, _ = h.DB.Exec(r.Context(),
		`UPDATE refresh_tokens SET revoked = true WHERE token_hash = $1`, sha256Hex(req.RefreshToken))
	JSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

// Me handles GET /api/auth/me
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	accountID := middleware.AccountID(r.Context())

	var handle, createdAt string
	err := h.DB.QueryRow(r.Context(),
		`SELECT handle, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"') FROM accounts WHERE id = $1`,
		accountID,
	).Scan(&handle, &createdAt)
	if err != nil {
		Error(w, http.StatusNotFound, "account not found")
		return
	}

	JSON(w, http.StatusOK, map[string]any{
		"account_id": accountID,
		"handle":     handle,
		"created_at": createdAt,
	})
}

// ClaimToken handles POST /api/auth/claim-token
// Links a purchase token to the account and retroactively verifies its comments.
func (h *Handler) ClaimToken(w http.ResponseWriter, r *http.Request) {
	accountID := middleware.AccountID(r.Context())

	var req struct {
		PurchaseToken string `json:"purchase_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PurchaseToken == "" {
		Error(w, http.StatusBadRequest, "purchase_token required")
		return
	}
	tokenHash := sha256Hex(req.PurchaseToken)

	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not claim token")
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck

	// Claim only if unclaimed and unexpired. Idempotent for the same account.
	var tokenID, clusterID string
	err = tx.QueryRow(r.Context(), `
		UPDATE purchase_tokens
		SET claimed = true, claimed_at = now(), claimed_account_id = $2
		WHERE token_hash = $1
		  AND expires_at > now()
		  AND (claimed = false OR claimed_account_id = $2)
		RETURNING id::text, cluster_id::text`,
		tokenHash, accountID,
	).Scan(&tokenID, &clusterID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			Error(w, http.StatusNotFound, "token invalid, expired, or already claimed by another account")
			return
		}
		Error(w, http.StatusInternalServerError, "could not claim token")
		return
	}

	// Retroactively mark this account's comments on that product as verified.
	if _, err := tx.Exec(r.Context(), `
		UPDATE comments
		SET verified_purchase = true, purchase_token_id = $1
		WHERE account_id = $2 AND cluster_id = $3 AND deleted = false`,
		tokenID, accountID, clusterID,
	); err != nil {
		Error(w, http.StatusInternalServerError, "could not claim token")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		Error(w, http.StatusInternalServerError, "could not claim token")
		return
	}

	JSON(w, http.StatusOK, map[string]any{"status": "claimed", "cluster_id": clusterID})
}

// MyComments handles GET /api/auth/my-comments
func (h *Handler) MyComments(w http.ResponseWriter, r *http.Request) {
	accountID := middleware.AccountID(r.Context())

	rows, err := h.DB.Query(r.Context(), `
		SELECT
			c.id::text, c.body, c.rating, c.verified_purchase,
			to_char(c.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
			c.post_id IS NOT NULL AS is_post,
			COALESCE(fp.slug, '')           AS post_slug,
			COALESCE(fp.title, '')          AS post_title,
			COALESCE(pc.id::text, '')       AS cluster_id,
			COALESCE(pc.canonical_name, '') AS product_name
		FROM comments c
		LEFT JOIN forum_posts fp     ON fp.id = c.post_id
		LEFT JOIN product_clusters pc ON pc.id = c.cluster_id
		WHERE c.account_id = $1 AND c.deleted = false
		ORDER BY c.created_at DESC
		LIMIT 200`, accountID)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	type myComment struct {
		ID               string `json:"id"`
		Body             string `json:"body"`
		Rating           *int   `json:"rating"`
		VerifiedPurchase bool   `json:"verified_purchase"`
		CreatedAt        string `json:"created_at"`
		IsPost           bool   `json:"is_post"`
		PostSlug         string `json:"post_slug,omitempty"`
		PostTitle        string `json:"post_title,omitempty"`
		ClusterID        string `json:"cluster_id,omitempty"`
		ProductName      string `json:"product_name,omitempty"`
	}

	items := []myComment{}
	for rows.Next() {
		var m myComment
		var rating *int
		if err := rows.Scan(
			&m.ID, &m.Body, &rating, &m.VerifiedPurchase, &m.CreatedAt,
			&m.IsPost, &m.PostSlug, &m.PostTitle, &m.ClusterID, &m.ProductName,
		); err == nil {
			m.Rating = rating
			items = append(items, m)
		}
	}

	JSON(w, http.StatusOK, map[string]any{"comments": items})
}

// ── helpers ──────────────────────────────────────────────────────────────────

// issueAndRespond mints a token pair (outside any caller transaction) and writes
// the auth response.
func (h *Handler) issueAndRespond(w http.ResponseWriter, r *http.Request, accountID, handle string, status int) {
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not issue session")
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck

	access, refresh, err := h.mintTokensTx(r, tx, accountID, handle)
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not issue session")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		Error(w, http.StatusInternalServerError, "could not issue session")
		return
	}

	JSON(w, status, authResponse{
		AccountID: accountID, Handle: handle, AccessToken: access, RefreshToken: refresh,
	})
}

// mintTokensTx signs a JWT access token and stores a new refresh token row.
func (h *Handler) mintTokensTx(r *http.Request, tx pgx.Tx, accountID, handle string) (access, refresh string, err error) {
	now := time.Now()
	access, err = auth.SignAccess(h.Cfg.JWTSecret, accountID, handle, accessTTL, now)
	if err != nil {
		return "", "", err
	}

	raw := make([]byte, 32)
	if _, err = rand.Read(raw); err != nil {
		return "", "", err
	}
	refresh = hex.EncodeToString(raw)

	if _, err = tx.Exec(r.Context(),
		`INSERT INTO refresh_tokens (account_id, token_hash, expires_at) VALUES ($1, $2, now() + $3::interval)`,
		accountID, sha256Hex(refresh), refreshIntervalString,
	); err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

const refreshIntervalString = "30 days"

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
