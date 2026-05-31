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
	h := &Handler{DB: db, River: rc}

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
		r.Get("/products",      h.ListProducts)
		r.Get("/products/new",  h.NewProducts)
		r.Get("/products/{id}", h.GetProduct)

		r.Get("/brands",        h.ListBrands)
		r.Get("/brands/{slug}", h.GetBrand)

		r.With(middleware.RateLimitStrict()).Post("/survey/response", h.SubmitSurvey)
		r.Get("/survey/results", h.GetSurveyResults)

		r.With(middleware.RateLimitStrict()).Post("/checkout/initiate", h.InitiateCheckout)
	})

	r.Route("/admin", func(r chi.Router) {
		r.Use(middleware.AdminOnly(cfg.AdminKey))
		r.Post("/scrape/trigger",              h.TriggerScrape)
		r.Post("/reprocess",                   h.Reprocess)
		r.Get("/review-queue",                 h.ListReviewQueue)
		r.Post("/review-queue/{id}/approve",   h.ApproveReview)
		r.Post("/review-queue/{id}/reject",    h.RejectReview)
		r.Get("/brands/pending",               h.ListPendingBrands)
		r.Post("/brands/{slug}/approve",       h.ApproveBrand)
	})

	return r
}

func corsOrigins(cfg *config.Config) []string {
	if cfg.IsDev() {
		return []string{"http://localhost:3000", "http://localhost:3001"}
	}
	return []string{"https://drtoke.in"}
}
