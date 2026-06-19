package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/dr-toke/api/internal/api/middleware"
)

// ── Forum posts ──────────────────────────────────────────────────────────────

type forumPost struct {
	ID           string   `json:"id"`
	Slug         string   `json:"slug"`
	Title        string   `json:"title"`
	Body         string   `json:"body,omitempty"`
	AuthorNote   *string  `json:"author_note"`
	MetaDesc     *string  `json:"meta_desc"`
	Tags         []string `json:"tags"`
	Published    bool     `json:"published"`
	CreatedAt    string   `json:"created_at"`
	CommentCount int      `json:"comment_count"`
}

// ListForumPosts handles GET /api/forum/posts
func (h *Handler) ListForumPosts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT
			fp.id::text, fp.slug, fp.title, fp.author_note, fp.meta_desc, fp.tags,
			to_char(fp.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = fp.id AND c.deleted = false)
		FROM forum_posts fp
		WHERE fp.published = true
		ORDER BY fp.created_at DESC
		LIMIT 100`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	posts := []forumPost{}
	for rows.Next() {
		var p forumPost
		if err := rows.Scan(
			&p.ID, &p.Slug, &p.Title, &p.AuthorNote, &p.MetaDesc, &p.Tags,
			&p.CreatedAt, &p.CommentCount,
		); err == nil {
			if p.Tags == nil {
				p.Tags = []string{}
			}
			posts = append(posts, p)
		}
	}

	JSON(w, http.StatusOK, map[string]any{"posts": posts})
}

// GetForumPost handles GET /api/forum/posts/{slug}
func (h *Handler) GetForumPost(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var p forumPost
	err := h.DB.QueryRow(r.Context(), `
		SELECT
			fp.id::text, fp.slug, fp.title, fp.body, fp.author_note, fp.meta_desc, fp.tags,
			fp.published, to_char(fp.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = fp.id AND c.deleted = false)
		FROM forum_posts fp
		WHERE fp.slug = $1 AND fp.published = true`, slug,
	).Scan(
		&p.ID, &p.Slug, &p.Title, &p.Body, &p.AuthorNote, &p.MetaDesc, &p.Tags,
		&p.Published, &p.CreatedAt, &p.CommentCount,
	)
	if err != nil {
		Error(w, http.StatusNotFound, "post not found")
		return
	}
	if p.Tags == nil {
		p.Tags = []string{}
	}

	JSON(w, http.StatusOK, map[string]any{"post": p})
}

var slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type forumPostInput struct {
	Slug       string   `json:"slug"`
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	AuthorNote string   `json:"author_note"`
	MetaDesc   string   `json:"meta_desc"`
	Tags       []string `json:"tags"`
}

// CreateForumPost handles POST /admin/forum/posts (admin-only)
func (h *Handler) CreateForumPost(w http.ResponseWriter, r *http.Request) {
	var in forumPostInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if !slugRe.MatchString(in.Slug) {
		Error(w, http.StatusBadRequest, "slug must be lowercase kebab-case")
		return
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Body) == "" {
		Error(w, http.StatusBadRequest, "title and body are required")
		return
	}
	if in.Tags == nil {
		in.Tags = []string{}
	}

	var id string
	err := h.DB.QueryRow(r.Context(), `
		INSERT INTO forum_posts (slug, title, body, author_note, meta_desc, tags)
		VALUES ($1, $2, $3, NULLIF($4,''), NULLIF($5,''), $6)
		RETURNING id::text`,
		in.Slug, in.Title, in.Body, in.AuthorNote, in.MetaDesc, in.Tags,
	).Scan(&id)
	if err != nil {
		Error(w, http.StatusConflict, "could not create post (slug may already exist)")
		return
	}

	JSON(w, http.StatusCreated, map[string]string{"id": id, "slug": in.Slug, "status": "draft"})
}

// UpdateForumPost handles PUT /admin/forum/posts/{slug} (admin-only)
func (h *Handler) UpdateForumPost(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	var in forumPostInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if in.Tags == nil {
		in.Tags = []string{}
	}

	tag, err := h.DB.Exec(r.Context(), `
		UPDATE forum_posts SET
			title = COALESCE(NULLIF($2,''), title),
			body  = COALESCE(NULLIF($3,''), body),
			author_note = NULLIF($4,''),
			meta_desc   = NULLIF($5,''),
			tags = $6,
			updated_at = now()
		WHERE slug = $1`,
		slug, in.Title, in.Body, in.AuthorNote, in.MetaDesc, in.Tags,
	)
	if err != nil || tag.RowsAffected() == 0 {
		Error(w, http.StatusNotFound, "post not found")
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "updated", "slug": slug})
}

// PublishForumPost handles POST /admin/forum/posts/{slug}/publish (admin-only)
func (h *Handler) PublishForumPost(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	tag, err := h.DB.Exec(r.Context(),
		`UPDATE forum_posts SET published = true, updated_at = now() WHERE slug = $1`, slug)
	if err != nil || tag.RowsAffected() == 0 {
		Error(w, http.StatusNotFound, "post not found")
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "published", "slug": slug})
}

// ── Comments ─────────────────────────────────────────────────────────────────

type commentOut struct {
	ID               string `json:"id"`
	Handle           string `json:"handle"`
	Body             string `json:"body"`
	VerifiedPurchase bool   `json:"verified_purchase"`
	Rating           *int   `json:"rating"`
	CreatedAt        string `json:"created_at"`
	IsOwn            bool   `json:"is_own"`
}

type commentInput struct {
	Body   string `json:"body"`
	Rating *int   `json:"rating"`
}

var tagStripRe = regexp.MustCompile(`<[^>]*>`)

// sanitizeBody removes any HTML tags and trims. The frontend renders as text
// (React escapes), but we strip here too so nothing harmful is ever stored.
func sanitizeBody(s string) string {
	return strings.TrimSpace(tagStripRe.ReplaceAllString(s, ""))
}

// ListPostComments handles GET /api/forum/posts/{slug}/comments
func (h *Handler) ListPostComments(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var postID string
	if err := h.DB.QueryRow(r.Context(),
		`SELECT id::text FROM forum_posts WHERE slug = $1 AND published = true`, slug,
	).Scan(&postID); err != nil {
		Error(w, http.StatusNotFound, "post not found")
		return
	}

	h.listComments(w, r, "c.post_id = $1", postID)
}

// AddPostComment handles POST /api/forum/posts/{slug}/comments (JWT)
func (h *Handler) AddPostComment(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	accountID := middleware.AccountID(r.Context())

	var postID string
	if err := h.DB.QueryRow(r.Context(),
		`SELECT id::text FROM forum_posts WHERE slug = $1 AND published = true`, slug,
	).Scan(&postID); err != nil {
		Error(w, http.StatusNotFound, "post not found")
		return
	}

	var in commentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}
	body := sanitizeBody(in.Body)
	if len(body) < 10 || len(body) > 1000 {
		Error(w, http.StatusBadRequest, "comment must be 10–1000 characters")
		return
	}
	if banned, _ := h.isBanned(r, accountID); banned {
		Error(w, http.StatusForbidden, "account suspended")
		return
	}

	var id, createdAt string
	err := h.DB.QueryRow(r.Context(), `
		INSERT INTO comments (account_id, post_id, body)
		VALUES ($1, $2, $3)
		RETURNING id::text, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
		accountID, postID, body,
	).Scan(&id, &createdAt)
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not post comment")
		return
	}

	JSON(w, http.StatusCreated, commentOut{
		ID: id, Handle: middleware.Handle(r.Context()), Body: body,
		CreatedAt: createdAt, IsOwn: true,
	})
}

// ListProductComments handles GET /api/products/{id}/comments
func (h *Handler) ListProductComments(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := uuid.Parse(id); err != nil {
		Error(w, http.StatusBadRequest, "invalid product id")
		return
	}
	h.listComments(w, r, "c.cluster_id = $1", id)
}

// AddProductComment handles POST /api/products/{id}/comments (JWT)
func (h *Handler) AddProductComment(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "id")
	accountID := middleware.AccountID(r.Context())
	if _, err := uuid.Parse(clusterID); err != nil {
		Error(w, http.StatusBadRequest, "invalid product id")
		return
	}

	// Cluster must exist.
	var exists bool
	if err := h.DB.QueryRow(r.Context(),
		`SELECT EXISTS(SELECT 1 FROM product_clusters WHERE id = $1)`, clusterID,
	).Scan(&exists); err != nil || !exists {
		Error(w, http.StatusNotFound, "product not found")
		return
	}

	var in commentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}
	body := sanitizeBody(in.Body)
	if len(body) < 10 || len(body) > 1000 {
		Error(w, http.StatusBadRequest, "comment must be 10–1000 characters")
		return
	}
	if in.Rating != nil && (*in.Rating < 1 || *in.Rating > 5) {
		Error(w, http.StatusBadRequest, "rating must be 1–5")
		return
	}
	if banned, _ := h.isBanned(r, accountID); banned {
		Error(w, http.StatusForbidden, "account suspended")
		return
	}

	// Does this account hold a claimed purchase token for this product?
	var tokenID *string
	_ = h.DB.QueryRow(r.Context(), `
		SELECT id::text FROM purchase_tokens
		WHERE claimed_account_id = $1 AND cluster_id = $2 AND claimed = true
		LIMIT 1`, accountID, clusterID,
	).Scan(&tokenID)
	verified := tokenID != nil

	var id, createdAt string
	err := h.DB.QueryRow(r.Context(), `
		INSERT INTO comments (account_id, cluster_id, body, rating, verified_purchase, purchase_token_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
		accountID, clusterID, body, in.Rating, verified, tokenID,
	).Scan(&id, &createdAt)
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not post comment")
		return
	}

	JSON(w, http.StatusCreated, commentOut{
		ID: id, Handle: middleware.Handle(r.Context()), Body: body,
		VerifiedPurchase: verified, Rating: in.Rating, CreatedAt: createdAt, IsOwn: true,
	})
}

// DeleteOwnComment handles DELETE /api/comments/{id} (JWT — own only)
func (h *Handler) DeleteOwnComment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	accountID := middleware.AccountID(r.Context())

	tag, err := h.DB.Exec(r.Context(),
		`UPDATE comments SET deleted = true WHERE id = $1 AND account_id = $2 AND deleted = false`,
		id, accountID)
	if err != nil || tag.RowsAffected() == 0 {
		Error(w, http.StatusNotFound, "comment not found")
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// AdminDeleteComment handles DELETE /admin/comments/{id} (admin-only)
func (h *Handler) AdminDeleteComment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	tag, err := h.DB.Exec(r.Context(),
		`UPDATE comments SET deleted = true, deleted_by_admin = true WHERE id = $1 AND deleted = false`, id)
	if err != nil || tag.RowsAffected() == 0 {
		Error(w, http.StatusNotFound, "comment not found")
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// ── shared comment listing ───────────────────────────────────────────────────

// listComments fetches a paginated, newest-first comment list for a target.
// targetClause is "c.post_id = $1" or "c.cluster_id = $1"; targetID is its value.
func (h *Handler) listComments(w http.ResponseWriter, r *http.Request, targetClause, targetID string) {
	page := intParam(r.URL.Query().Get("page"), 1)
	limit := intParam(r.URL.Query().Get("limit"), 20)
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit
	viewer := middleware.AccountID(r.Context()) // "" if unauthenticated

	var total int
	if err := h.DB.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM comments c WHERE `+targetClause+` AND c.deleted = false`, targetID,
	).Scan(&total); err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}

	rows, err := h.DB.Query(r.Context(), `
		SELECT
			c.id::text, a.handle, c.body, c.verified_purchase, c.rating,
			to_char(c.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
			(c.account_id::text = $2) AS is_own
		FROM comments c
		JOIN accounts a ON a.id = c.account_id
		WHERE `+targetClause+` AND c.deleted = false
		ORDER BY c.created_at DESC
		LIMIT $3 OFFSET $4`,
		targetID, viewer, limit, offset)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	comments := []commentOut{}
	for rows.Next() {
		var c commentOut
		var rating *int
		if err := rows.Scan(
			&c.ID, &c.Handle, &c.Body, &c.VerifiedPurchase, &rating, &c.CreatedAt, &c.IsOwn,
		); err == nil {
			c.Rating = rating
			comments = append(comments, c)
		}
	}
	if err := rows.Err(); err != nil && err != pgx.ErrNoRows {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}

	JSON(w, http.StatusOK, map[string]any{
		"comments": comments,
		"total":    total,
		"page":     page,
		"per_page": limit,
	})
}

func (h *Handler) isBanned(r *http.Request, accountID string) (bool, error) {
	var banned bool
	err := h.DB.QueryRow(r.Context(), `SELECT banned FROM accounts WHERE id = $1`, accountID).Scan(&banned)
	return banned, err
}
