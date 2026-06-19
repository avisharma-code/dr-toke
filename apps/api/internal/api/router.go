package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/dr-toke/api/internal/api/middleware"
	"github.com/dr-toke/api/internal/config"
)

func NewRouter(cfg *config.Config, db *pgxpool.Pool, rc *river.Client[pgx.Tx]) http.Handler {
	h := &Handler{DB: db, River: rc, Cfg: cfg}

	trustedCIDRs := middleware.ParseCIDRs(strings.Split(cfg.TrustedProxyCIDRs, ","))

	r := chi.NewRouter()

	r.Use(middleware.RealIP(trustedCIDRs)) // safe: only trusts forwarding from known proxies
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(chimw.Recoverer)
	r.Use(middleware.RateLimit())

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   corsOrigins(cfg),
		AllowedMethods:   []string{"GET", "POST", "PUT", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-Id"},
		ExposedHeaders:   []string{"X-Request-Id"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/healthz", h.Health)

	// Dashboard: dev only — never compiled into production builds
	if cfg.IsDev() {
		r.Get("/dashboard", h.Dashboard)
	}

	r.Route("/api", func(r chi.Router) {
		r.Get("/products", h.ListProducts)
		r.Get("/compare", h.CompareList)
		r.Get("/products/new", h.NewProducts)
		r.Get("/products/{id}", h.GetProduct)
		r.Get("/products/{id}/comments", h.ListProductComments)
		r.With(middleware.JWT(cfg)).Post("/products/{id}/comments", h.AddProductComment)

		r.Get("/brands", h.ListBrands)
		r.Get("/brands/{slug}", h.GetBrand)

		// ── Reference content (DB-backed, self-correcting; see reference.go) ──
		r.Get("/states", h.ListStates)
		r.Get("/roa", h.ListROA)
		r.Get("/aggregators", h.ListAggregators)

		r.With(middleware.RateLimitStrict()).Post("/survey/response", h.SubmitSurvey)
		r.Get("/survey/results", h.GetSurveyResults)

		r.With(middleware.RateLimitStrict()).Post("/checkout/initiate", h.InitiateCheckout)

		// ── Auth (pseudonymous, no PII) ──────────────────────────────────────
		r.With(middleware.RateLimitStrict()).Post("/auth/register", h.Register)
		r.With(middleware.RateLimitStrict()).Post("/auth/login", h.Login)
		r.Post("/auth/refresh", h.RefreshToken)
		r.Post("/auth/logout", h.Logout)
		r.With(middleware.JWT(cfg)).Get("/auth/me", h.Me)
		r.With(middleware.JWT(cfg)).Post("/auth/claim-token", h.ClaimToken)
		r.With(middleware.JWT(cfg)).Get("/auth/my-comments", h.MyComments)

		// ── Forum (public read, admin write; comments require JWT) ────────────
		r.Get("/forum/posts", h.ListForumPosts)
		r.Get("/forum/posts/{slug}", h.GetForumPost)
		r.Get("/forum/posts/{slug}/comments", h.ListPostComments)
		r.With(middleware.JWT(cfg)).Post("/forum/posts/{slug}/comments", h.AddPostComment)

		// ── Comments: delete own ─────────────────────────────────────────────
		r.With(middleware.JWT(cfg)).Delete("/comments/{id}", h.DeleteOwnComment)
	})

	r.Route("/admin", func(r chi.Router) {
		r.Use(middleware.AdminOnly(cfg.AdminKey))
		r.Post("/scrape/trigger", h.TriggerScrape)
		r.Post("/reprocess", h.Reprocess)
		r.Post("/prune-orphans", h.PruneOrphans)
		r.Get("/review-queue", h.ListReviewQueue)
		r.Post("/review-queue/{id}/approve", h.ApproveReview)
		r.Post("/review-queue/{id}/reject", h.RejectReview)
		r.Post("/review-queue/{id}/reject-brand", h.RejectBrand)
		r.Get("/brands/pending", h.ListPendingBrands)
		r.Post("/brands/{slug}/approve", h.ApproveBrand)
		r.Get("/analytics/clicks", h.ClickAnalytics)

		// Reference content health + re-verification (self-correction surface)
		r.Get("/reference/health", h.ReferenceHealth)
		r.Post("/reference/recheck", h.RecheckReference)
		r.Post("/states/{slug}", h.VerifyState)
		r.Post("/aggregators/{slug}", h.VerifyAggregator)

		// Forum editorial (admin-only)
		r.Post("/forum/posts", h.CreateForumPost)
		r.Put("/forum/posts/{slug}", h.UpdateForumPost)
		r.Post("/forum/posts/{slug}/publish", h.PublishForumPost)
		r.Delete("/comments/{id}", h.AdminDeleteComment)
	})

	return r
}

func corsOrigins(cfg *config.Config) []string {
	if cfg.IsDev() {
		return []string{"http://localhost:3000", "http://localhost:3001"}
	}
	return []string{"https://drtoke.in"}
}
