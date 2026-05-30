package api

import (
	"net/http"
	"strconv"
)

type ProductListing struct {
	Source      string  `json:"source"`
	PriceINR    float64 `json:"price_inr"`
	PricePMG    *float64 `json:"price_per_mg,omitempty"`
	SourceURL   string  `json:"source_url"`
	AffiliateURL *string `json:"affiliate_url"`
	InStock     bool    `json:"in_stock"`
}

type BrandSummary struct {
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Ayush bool   `json:"ayush"`
	FSSAI bool   `json:"fssai"`
}

type Product struct {
	ID                   string           `json:"id"`
	Name                 string           `json:"name"`
	Slug                 string           `json:"slug"`
	Brand                BrandSummary     `json:"brand"`
	Category             string           `json:"category"`
	ExtractType          string           `json:"extract_type"`
	CarrierOil           string           `json:"carrier_oil"`
	ConcentrationMG      *float64         `json:"concentration_mg"`
	VolumeML             *float64         `json:"volume_ml"`
	WeightG              *float64         `json:"weight_g,omitempty"`
	BestPriceINR         *float64         `json:"best_price_inr"`
	BestPricePMG         *float64         `json:"best_price_per_mg"`
	BestListing          *ProductListing  `json:"best_listing"`
	OtherListings        []ProductListing `json:"other_listings"`
	ImageURL             *string          `json:"image_url"`
	COAAvailable         bool             `json:"coa_available"`
	COAUrl               *string          `json:"coa_url,omitempty"`
	InStock              bool             `json:"in_stock"`
	PrescriptionRequired bool             `json:"prescription_required"`
	FirstSeenAt          string           `json:"first_seen_at"`
}

// ListProducts handles GET /api/products
// Supported query params: category, extract, carrier, brand, in_stock, sort, page, limit
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	category := q.Get("category")
	extract := q.Get("extract")
	carrier := q.Get("carrier")
	brand := q.Get("brand")
	inStockOnly := q.Get("in_stock") != "false"
	sort := q.Get("sort") // "value" (₹/mg), "price", "new"
	page := intParam(q.Get("page"), 1)
	limit := intParam(q.Get("limit"), 24)
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	// Build dynamic WHERE clauses
	args := []any{}
	where := "WHERE 1=1"
	add := func(clause string, val any) {
		args = append(args, val)
		where += " AND " + clause + " $" + strconv.Itoa(len(args))
	}

	if category != "" {
		add("pc.category =", category)
	}
	if extract != "" {
		add("pc.extract_type =", extract)
	}
	if carrier != "" {
		add("pc.carrier_oil =", carrier)
	}
	if brand != "" {
		add("b.slug =", brand)
	}
	if inStockOnly {
		where += " AND pc.in_stock = true"
	}

	orderBy := "pc.first_seen_at DESC"
	switch sort {
	case "value":
		orderBy = "pc.best_price_per_mg ASC NULLS LAST"
	case "price":
		orderBy = "pc.best_price_inr ASC NULLS LAST"
	case "new":
		orderBy = "pc.first_seen_at DESC"
	}

	// Count total
	var total int
	countSQL := `
		SELECT COUNT(*) FROM product_clusters pc
		JOIN brands b ON b.id = pc.brand_id ` + where
	if err := h.DB.QueryRow(r.Context(), countSQL, args...).Scan(&total); err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}

	// Main query with best listing joined
	args = append(args, limit, offset)
	limitArg := len(args) - 1
	offsetArg := len(args)

	sql := `
		SELECT
			pc.id, pc.canonical_name, pc.slug,
			b.slug, b.name, b.ayush, b.fssai,
			pc.category, pc.extract_type, pc.carrier_oil,
			pc.concentration_mg, pc.volume_ml, pc.weight_g,
			pc.best_price_inr, pc.best_price_per_mg,
			pc.image_url, pc.coa_available, pc.coa_url,
			pc.in_stock,
			to_char(pc.first_seen_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
			-- best listing inline
			pl.source_slug, pl.price_inr, pl.source_url, pl.affiliate_url, pl.in_stock
		FROM product_clusters pc
		JOIN brands b ON b.id = pc.brand_id
		LEFT JOIN product_listings pl
			ON pl.cluster_id = pc.id AND pl.source_slug = pc.best_source_slug
		` + where + `
		ORDER BY ` + orderBy + `
		LIMIT $` + strconv.Itoa(limitArg) + ` OFFSET $` + strconv.Itoa(offsetArg)

	rows, err := h.DB.Query(r.Context(), sql, args...)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	products := []Product{}
	for rows.Next() {
		var p Product
		var bs BrandSummary
		var bl ProductListing
		var hasBL bool
		var blSource, blSourceURL *string
		var blPrice *float64
		var blAff *string
		var blStock *bool

		err := rows.Scan(
			&p.ID, &p.Name, &p.Slug,
			&bs.Slug, &bs.Name, &bs.Ayush, &bs.FSSAI,
			&p.Category, &p.ExtractType, &p.CarrierOil,
			&p.ConcentrationMG, &p.VolumeML, &p.WeightG,
			&p.BestPriceINR, &p.BestPricePMG,
			&p.ImageURL, &p.COAAvailable, &p.COAUrl,
			&p.InStock, &p.FirstSeenAt,
			&blSource, &blPrice, &blSourceURL, &blAff, &blStock,
		)
		if err != nil {
			continue
		}

		p.Brand = bs
		p.OtherListings = []ProductListing{}

		if blSource != nil {
			hasBL = true
			bl.Source = *blSource
			if blPrice != nil {
				bl.PriceINR = *blPrice
			}
			if blSourceURL != nil {
				bl.SourceURL = *blSourceURL
			}
			bl.AffiliateURL = blAff
			if blStock != nil {
				bl.InStock = *blStock
			}
			if p.BestPricePMG != nil {
				v := *p.BestPricePMG
				bl.PricePMG = &v
			}
		}
		if hasBL {
			p.BestListing = &bl
		}

		products = append(products, p)
	}

	JSON(w, http.StatusOK, map[string]any{
		"products": products,
		"total":    total,
		"page":     page,
		"per_page": limit,
	})
}

// GetProduct handles GET /api/products/{id}
func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	// TODO: full detail with all listings + price history
	JSON(w, http.StatusNotImplemented, map[string]string{"error": "not implemented yet"})
}

// NewProducts handles GET /api/products/new
func (h *Handler) NewProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT pc.id, pc.canonical_name, pc.slug, b.name,
		       pc.category, pc.best_price_inr, pc.best_price_per_mg,
		       pc.image_url, pc.first_seen_at
		FROM product_clusters pc
		JOIN brands b ON b.id = pc.brand_id
		WHERE pc.first_seen_at > now() - interval '30 days'
		  AND pc.in_stock = true
		ORDER BY pc.first_seen_at DESC
		LIMIT 50`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	type newProduct struct {
		ID          string   `json:"id"`
		Name        string   `json:"name"`
		Slug        string   `json:"slug"`
		Brand       string   `json:"brand"`
		Category    string   `json:"category"`
		BestPrice   *float64 `json:"best_price_inr"`
		BestPricePMG *float64 `json:"best_price_per_mg"`
		ImageURL    *string  `json:"image_url"`
		FirstSeenAt string   `json:"first_seen_at"`
	}

	products := []newProduct{}
	for rows.Next() {
		var p newProduct
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Slug, &p.Brand,
			&p.Category, &p.BestPrice, &p.BestPricePMG,
			&p.ImageURL, &p.FirstSeenAt,
		); err == nil {
			products = append(products, p)
		}
	}

	JSON(w, http.StatusOK, map[string]any{"products": products})
}

func intParam(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return def
	}
	return n
}
