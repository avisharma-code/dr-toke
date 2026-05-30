package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dr-toke/api/internal/api/middleware"
	"github.com/dr-toke/api/internal/config"
)

func NewRouter(cfg *config.Config, db *pgxpool.Pool) http.Handler {
	h := &Handler{DB: db}

	r := chi.NewRouter()

	// Base middleware
	r.Use(chimw.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(chimw.Recoverer)
	r.Use(middleware.RateLimit())

	// CORS — allow frontend origins
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   corsOrigins(cfg),
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-Id"},
		ExposedHeaders:   []string{"X-Request-Id"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Public
	r.Get("/healthz", h.Health)

	r.Route("/api", func(r chi.Router) {
		// Products catalogue
		r.Get("/products",     h.ListProducts)
		r.Get("/products/new", h.NewProducts)
		r.Get("/products/{id}", h.GetProduct)

		// Brands
		r.Get("/brands",       h.ListBrands)
		r.Get("/brands/{slug}", h.GetBrand)

		// Survey (no auth, aggregate only)
		r.With(middleware.RateLimitStrict()).Post("/survey/response", h.SubmitSurvey)
		r.Get("/survey/results", h.GetSurveyResults)

		// Checkout (purchase token issuance)
		r.With(middleware.RateLimitStrict()).Post("/checkout/initiate", h.InitiateCheckout)
	})

	// Admin — bearer token protected
	r.Route("/admin", func(r chi.Router) {
		r.Use(middleware.AdminOnly(cfg.AdminKey))

		r.Post("/scrape/trigger", h.TriggerScrape)
		r.Get("/review-queue",    h.ListReviewQueue)
		r.Post("/review-queue/{id}/approve", h.ApproveReview)
		r.Post("/review-queue/{id}/reject",  h.RejectReview)
	})

	return r
}

func corsOrigins(cfg *config.Config) []string {
	if cfg.IsDev() {
		return []string{"http://localhost:3000", "http://localhost:3001"}
	}
	return []string{"https://drtoke.in"}
}
