package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/dr-toke/api/internal/jobs"
)

type Brand struct {
	ID           string   `json:"id"`
	Slug         string   `json:"slug"`
	Name         string   `json:"name"`
	FullName     *string  `json:"full_name,omitempty"`
	City         *string  `json:"city,omitempty"`
	State        *string  `json:"state,omitempty"`
	WebsiteURL   *string  `json:"website_url,omitempty"`
	Description  *string  `json:"description,omitempty"`
	Ayush        bool     `json:"ayush"`
	FSSAI        bool     `json:"fssai"`
	COAAvailable bool     `json:"coa_available"`
	Verified     bool     `json:"verified"`
	Highlight    *string  `json:"highlight,omitempty"`
	LastVerified *string  `json:"last_verified,omitempty"`
	Categories   []string `json:"categories"`
	ProductCount int      `json:"product_count"`
}

// brandCategoriesSQL aggregates the distinct in-stock product categories for a
// brand (flattening the multi-category array), used to drive directory filters.
const brandCategoriesSQL = `
	COALESCE((
		SELECT array_agg(DISTINCT cat ORDER BY cat)
		FROM product_clusters pc2, unnest(pc2.categories) AS cat
		WHERE pc2.brand_id = b.id AND pc2.in_stock = true
	), '{}')`

// ListBrands handles GET /api/brands
func (h *Handler) ListBrands(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT
			b.id, b.slug, b.name, b.full_name, b.city, b.state,
			b.website_url, b.description, b.ayush, b.fssai,
			b.coa_available, b.verified, b.highlight,
			to_char(b.last_verified, 'YYYY-MM-DD'),
			`+brandCategoriesSQL+` AS categories,
			COUNT(pc.id) AS product_count
		FROM brands b
		LEFT JOIN product_clusters pc ON pc.brand_id = b.id AND pc.in_stock = true
		WHERE b.approved = true
		GROUP BY b.id
		ORDER BY product_count DESC, b.name ASC`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	brands := []Brand{}
	for rows.Next() {
		var b Brand
		if err := rows.Scan(
			&b.ID, &b.Slug, &b.Name, &b.FullName, &b.City, &b.State,
			&b.WebsiteURL, &b.Description, &b.Ayush, &b.FSSAI,
			&b.COAAvailable, &b.Verified, &b.Highlight, &b.LastVerified,
			&b.Categories, &b.ProductCount,
		); err == nil {
			if b.Categories == nil {
				b.Categories = []string{}
			}
			brands = append(brands, b)
		}
	}

	JSON(w, http.StatusOK, map[string]any{"brands": brands})
}

// GetBrand handles GET /api/brands/{slug}
func (h *Handler) GetBrand(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var b Brand
	err := h.DB.QueryRow(r.Context(), `
		SELECT
			b.id, b.slug, b.name, b.full_name, b.city, b.state,
			b.website_url, b.description, b.ayush, b.fssai,
			b.coa_available, b.verified, b.highlight,
			to_char(b.last_verified, 'YYYY-MM-DD'),
			`+brandCategoriesSQL+`,
			COUNT(pc.id)
		FROM brands b
		LEFT JOIN product_clusters pc ON pc.brand_id = b.id AND pc.in_stock = true
		WHERE b.slug = $1 AND b.approved = true
		GROUP BY b.id`, slug,
	).Scan(
		&b.ID, &b.Slug, &b.Name, &b.FullName, &b.City, &b.State,
		&b.WebsiteURL, &b.Description, &b.Ayush, &b.FSSAI,
		&b.COAAvailable, &b.Verified, &b.Highlight, &b.LastVerified,
		&b.Categories, &b.ProductCount,
	)
	if err != nil {
		Error(w, http.StatusNotFound, "brand not found")
		return
	}
	if b.Categories == nil {
		b.Categories = []string{}
	}

	// Products for this brand
	prows, err := h.DB.Query(r.Context(), `
		SELECT
			pc.id, pc.canonical_name, pc.slug, pc.category,
			pc.extract_type, pc.carrier_oil, pc.concentration_mg,
			pc.volume_ml, pc.best_price_inr, pc.best_price_per_mg,
			pc.image_url, pc.in_stock
		FROM product_clusters pc
		WHERE pc.brand_id = $1
		ORDER BY pc.best_price_per_mg ASC NULLS LAST`, b.ID)
	if err != nil {
		JSON(w, http.StatusOK, map[string]any{"brand": b, "products": []any{}})
		return
	}
	defer prows.Close()

	type prod struct {
		ID          string   `json:"id"`
		Name        string   `json:"name"`
		Slug        string   `json:"slug"`
		Category    string   `json:"category"`
		ExtractType string   `json:"extract_type"`
		CarrierOil  string   `json:"carrier_oil"`
		ConcMG      *float64 `json:"concentration_mg"`
		VolumeML    *float64 `json:"volume_ml"`
		BestPrice   *float64 `json:"best_price_inr"`
		BestPMG     *float64 `json:"best_price_per_mg"`
		ImageURL    *string  `json:"image_url"`
		InStock     bool     `json:"in_stock"`
	}

	products := []prod{}
	for prows.Next() {
		var p prod
		if err := prows.Scan(
			&p.ID, &p.Name, &p.Slug, &p.Category,
			&p.ExtractType, &p.CarrierOil, &p.ConcMG,
			&p.VolumeML, &p.BestPrice, &p.BestPMG,
			&p.ImageURL, &p.InStock,
		); err == nil {
			products = append(products, p)
		}
	}

	JSON(w, http.StatusOK, map[string]any{"brand": b, "products": products})
}

// ApproveBrand handles POST /admin/brands/{slug}/approve
// Called after manually verifying a brand's Ayush/FSSAI credentials.
func (h *Handler) ApproveBrand(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var req struct {
		Ayush        bool   `json:"ayush"`
		FSSAI        bool   `json:"fssai"`
		COAAvailable bool   `json:"coa_available"`
		Note         string `json:"note"` // internal note for audit trail
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}

	tag, err := h.DB.Exec(r.Context(), `
		UPDATE brands SET
			approved      = true,
			ayush         = $2,
			fssai         = $3,
			coa_available = $4,
			last_verified = now()
		WHERE slug = $1`, slug, req.Ayush, req.FSSAI, req.COAAvailable)
	if err != nil || tag.RowsAffected() == 0 {
		Error(w, http.StatusNotFound, "brand not found")
		return
	}

	// Re-queue any products from this brand that were blocked on unknown_brand
	rows, err := h.DB.Query(r.Context(), `
		SELECT rq.raw_product_id
		FROM review_queue rq
		JOIN raw_products rp ON rp.id = rq.raw_product_id
		WHERE rq.reason = 'unknown_brand'
		  AND rq.status = 'pending'
		  AND rp.norm_brand_slug = $1`, slug)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var rawID string
			if rows.Scan(&rawID) == nil {
				_, _ = h.DB.Exec(r.Context(),
					`UPDATE review_queue SET status='approved', reviewed_at=now() WHERE raw_product_id=$1`, rawID)
				_, _ = h.DB.Exec(r.Context(),
					`UPDATE raw_products SET compliance_status='passed' WHERE id=$1`, rawID)
				_, _ = h.River.Insert(r.Context(), jobs.DedupArgs{RawProductID: rawID}, nil)
			}
		}
	}

	JSON(w, http.StatusOK, map[string]string{"status": "approved", "slug": slug})
}

// ListPendingBrands handles GET /admin/brands/pending
// Shows brands discovered by the scraper that haven't been verified yet.
func (h *Handler) ListPendingBrands(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT DISTINCT rp.norm_brand_slug, COUNT(*) AS queued_products
		FROM review_queue rq
		JOIN raw_products rp ON rp.id = rq.raw_product_id
		WHERE rq.reason = 'unknown_brand'
		  AND rq.status = 'pending'
		  AND rp.norm_brand_slug IS NOT NULL
		GROUP BY rp.norm_brand_slug
		ORDER BY queued_products DESC`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	type pending struct {
		Slug           string `json:"slug"`
		QueuedProducts int    `json:"queued_products"`
	}
	items := []pending{}
	for rows.Next() {
		var p pending
		if rows.Scan(&p.Slug, &p.QueuedProducts) == nil {
			items = append(items, p)
		}
	}

	JSON(w, http.StatusOK, map[string]any{
		"pending_brands": items,
		"note":           "Verify each against ayush.gov.in and foscos.fssai.gov.in before approving",
	})
}
