package api

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type ProductListing struct {
	ListingID    string  `json:"listing_id,omitempty"`
	Source       string  `json:"source"`
	PriceINR     float64 `json:"price_inr"`
	SourceURL    string  `json:"source_url"`
	AffiliateURL *string `json:"affiliate_url"`
	InStock      bool    `json:"in_stock"`
}

type BrandSummary struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Ayush    bool   `json:"ayush"`
	FSSAI    bool   `json:"fssai"`
	Verified bool   `json:"verified"`
}

// Cannabinoids carries the explicit mg breakdown so ₹/mg is never ambiguous.
type Cannabinoids struct {
	CBDMg   *float64 `json:"cbd_mg"`
	THCMg   *float64 `json:"thc_mg"`
	TotalMg *float64 `json:"total_cannabinoids_mg"`
	// "cbd" | "thc" | "total" | "hemp_seed" | "unknown" — what the mg measures
	ConcentrationType string `json:"concentration_type"`
}

type Product struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Slug         string       `json:"slug"`
	Brand        BrandSummary `json:"brand"`
	Category     string       `json:"category"`   // primary
	Categories   []string     `json:"categories"` // all applicable
	ExtractType  string       `json:"extract_type"`
	CarrierOil   string       `json:"carrier_oil"`
	Cannabinoids Cannabinoids `json:"cannabinoids"`
	VolumeML     *float64     `json:"volume_ml"`
	WeightG      *float64     `json:"weight_g,omitempty"`
	BestPriceINR *float64     `json:"best_price_inr"`
	// ₹ per mg of the dominant cannabinoid (see cannabinoids.concentration_type).
	// null for hemp-seed/nutrition products where ₹/mg is meaningless.
	BestPricePerMg       *float64         `json:"best_price_per_mg"`
	CBDPricePerMg        *float64         `json:"cbd_price_per_mg"`   // ₹ per mg of CBD (null if no CBD)
	THCPricePerMg        *float64         `json:"thc_price_per_mg"`   // ₹ per mg of THC (null if no THC)
	PricePerMgBasis      string           `json:"price_per_mg_basis"` // human label: "CBD", "THC", "total cannabinoids", or "n/a"
	BestListing          *ProductListing  `json:"best_listing"`
	OtherListings        []ProductListing `json:"other_listings"`
	ImageURL             *string          `json:"image_url"`
	COAAvailable         bool             `json:"coa_available"`
	InStock              bool             `json:"in_stock"`
	PrescriptionRequired bool             `json:"prescription_required"`
	FirstSeenAt          string           `json:"first_seen_at"`
}

func pmgBasis(t string) string {
	switch t {
	case "cbd":
		return "CBD"
	case "thc":
		return "THC"
	case "total":
		return "total cannabinoids"
	case "hemp_seed":
		return "n/a (hemp food — no cannabinoids)"
	default:
		return "n/a"
	}
}

// ListProducts handles GET /api/products
// Query params: category, extract, carrier, brand, in_stock, verified, rx, sort, page, limit
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := intParam(q.Get("page"), 1)
	limit := intParam(q.Get("limit"), 24)
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	args := []any{}
	where := "WHERE 1=1"
	add := func(clause string, val any) {
		args = append(args, val)
		where += " AND " + clause + " $" + strconv.Itoa(len(args))
	}

	// category matches the multi-category array OR the primary column.
	// With no explicit category, the catalogue is the HUMAN catalogue: pet and
	// apparel are kept out by default (browsed separately via their own pill).
	if v := q.Get("category"); v != "" {
		args = append(args, v)
		where += " AND ($" + strconv.Itoa(len(args)) + " = ANY(pc.categories) OR pc.category::text = $" + strconv.Itoa(len(args)) + ")"
	} else {
		// Human catalogue: exclude anything tagged pet/apparel in the primary
		// column OR the multi-category array (the array catches clusters whose
		// primary is stale, e.g. a "Dog Mantra" still primaried as smokable).
		where += " AND pc.category NOT IN ('pet','apparel')" +
			" AND NOT (pc.categories && ARRAY['pet','apparel']::text[])"
	}
	if v := q.Get("extract"); v != "" {
		add("pc.extract_type::text =", v)
	}
	if v := q.Get("carrier"); v != "" {
		add("pc.carrier_oil::text =", v)
	}
	if v := q.Get("brand"); v != "" {
		add("b.slug =", v)
	}
	if q.Get("verified") == "true" {
		where += " AND pc.brand_verified = true"
	}
	if q.Get("rx") == "true" {
		where += " AND pc.prescription_required = true"
	}
	if q.Get("rx") == "false" {
		where += " AND pc.prescription_required = false"
	}
	if q.Get("in_stock") != "false" {
		where += " AND pc.in_stock = true"
	}

	// basis scopes ₹/mg comparison to ONE cannabinoid so the value sort is
	// like-with-like ("cheapest per mg of CBD"). Empty = headline (dominant) basis.
	basis := q.Get("basis")
	valueCol := "pc.best_price_per_mg"
	switch basis {
	case "cbd":
		where += " AND pc.cbd_mg > 0"
		valueCol = "pc.cbd_price_per_mg"
	case "thc":
		where += " AND pc.thc_mg > 0"
		valueCol = "pc.thc_price_per_mg"
	}

	orderBy := "pc.first_seen_at DESC"
	switch q.Get("sort") {
	case "value":
		orderBy = valueCol + " ASC NULLS LAST"
	case "price":
		orderBy = "pc.best_price_inr ASC NULLS LAST"
	case "new":
		orderBy = "pc.first_seen_at DESC"
	}
	// Smokable browsing: ready-to-smoke units (pre-rolls, herbal cigarettes)
	// take the top spots ahead of loose smoking blends, whatever the secondary
	// sort.
	if q.Get("category") == "smokable" {
		orderBy = `(pc.canonical_name ~* 'pre[- ]?roll|cigarette|rolled') DESC, ` + orderBy
	}

	var total int
	countSQL := `SELECT COUNT(*) FROM product_clusters pc JOIN brands b ON b.id = pc.brand_id ` + where
	if err := h.DB.QueryRow(r.Context(), countSQL, args...).Scan(&total); err != nil {
		Error(w, http.StatusInternalServerError, "count query failed")
		return
	}

	args = append(args, limit, offset)
	limitArg := strconv.Itoa(len(args) - 1)
	offsetArg := strconv.Itoa(len(args))

	sql := `
		SELECT
			pc.id, pc.canonical_name, pc.slug,
			b.slug, b.name, b.ayush, b.fssai, b.verified,
			pc.category, pc.categories, pc.extract_type, pc.carrier_oil,
			pc.cbd_mg, pc.thc_mg, pc.total_cannabinoids_mg, pc.concentration_type,
			pc.volume_ml, pc.weight_g,
			pc.best_price_inr, pc.best_price_per_mg,
			pc.cbd_price_per_mg, pc.thc_price_per_mg,
			pc.image_url, pc.coa_available,
			pc.in_stock, pc.prescription_required,
			to_char(pc.first_seen_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
			pl.id, pl.source_slug, pl.price_inr, pl.source_url, pl.affiliate_url, pl.in_stock
		FROM product_clusters pc
		JOIN brands b ON b.id = pc.brand_id
		LEFT JOIN product_listings pl
			ON pl.cluster_id = pc.id AND pl.source_slug = pc.best_source_slug
		` + where + `
		ORDER BY ` + orderBy + `
		LIMIT $` + limitArg + ` OFFSET $` + offsetArg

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
		var blID, blSource, blSourceURL, blAff *string
		var blPrice *float64
		var blStock *bool

		err := rows.Scan(
			&p.ID, &p.Name, &p.Slug,
			&bs.Slug, &bs.Name, &bs.Ayush, &bs.FSSAI, &bs.Verified,
			&p.Category, &p.Categories, &p.ExtractType, &p.CarrierOil,
			&p.Cannabinoids.CBDMg, &p.Cannabinoids.THCMg, &p.Cannabinoids.TotalMg, &p.Cannabinoids.ConcentrationType,
			&p.VolumeML, &p.WeightG,
			&p.BestPriceINR, &p.BestPricePerMg,
			&p.CBDPricePerMg, &p.THCPricePerMg,
			&p.ImageURL, &p.COAAvailable,
			&p.InStock, &p.PrescriptionRequired,
			&p.FirstSeenAt,
			&blID, &blSource, &blPrice, &blSourceURL, &blAff, &blStock,
		)
		if err != nil {
			continue
		}

		p.Brand = bs
		p.OtherListings = []ProductListing{}
		if p.Categories == nil {
			p.Categories = []string{}
		}
		p.PricePerMgBasis = pmgBasis(p.Cannabinoids.ConcentrationType)

		if blSource != nil {
			bl := ProductListing{Source: *blSource, AffiliateURL: blAff}
			if blID != nil {
				bl.ListingID = *blID
			}
			if blPrice != nil {
				bl.PriceINR = *blPrice
			}
			if blSourceURL != nil {
				bl.SourceURL = *blSourceURL
			}
			if blStock != nil {
				bl.InStock = *blStock
			}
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

// GetProduct handles GET /api/products/{id} — full detail with all listings.
func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := uuid.Parse(id); err != nil {
		Error(w, http.StatusBadRequest, "invalid product id")
		return
	}

	var p Product
	var bs BrandSummary
	err := h.DB.QueryRow(r.Context(), `
		SELECT
			pc.id, pc.canonical_name, pc.slug,
			b.slug, b.name, b.ayush, b.fssai, b.verified,
			pc.category, pc.categories, pc.extract_type, pc.carrier_oil,
			pc.cbd_mg, pc.thc_mg, pc.total_cannabinoids_mg, pc.concentration_type,
			pc.volume_ml, pc.weight_g,
			pc.best_price_inr, pc.best_price_per_mg,
			pc.cbd_price_per_mg, pc.thc_price_per_mg,
			pc.image_url, pc.coa_available,
			pc.in_stock, pc.prescription_required,
			to_char(pc.first_seen_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		FROM product_clusters pc
		JOIN brands b ON b.id = pc.brand_id
		WHERE pc.id = $1`, id,
	).Scan(
		&p.ID, &p.Name, &p.Slug,
		&bs.Slug, &bs.Name, &bs.Ayush, &bs.FSSAI, &bs.Verified,
		&p.Category, &p.Categories, &p.ExtractType, &p.CarrierOil,
		&p.Cannabinoids.CBDMg, &p.Cannabinoids.THCMg, &p.Cannabinoids.TotalMg, &p.Cannabinoids.ConcentrationType,
		&p.VolumeML, &p.WeightG,
		&p.BestPriceINR, &p.BestPricePerMg,
		&p.CBDPricePerMg, &p.THCPricePerMg,
		&p.ImageURL, &p.COAAvailable,
		&p.InStock, &p.PrescriptionRequired,
		&p.FirstSeenAt,
	)
	if err != nil {
		Error(w, http.StatusNotFound, "product not found")
		return
	}

	p.Brand = bs
	if p.Categories == nil {
		p.Categories = []string{}
	}
	p.PricePerMgBasis = pmgBasis(p.Cannabinoids.ConcentrationType)
	p.OtherListings = []ProductListing{}

	// All listings, cheapest first. The cheapest in-stock one is the "best".
	rows, err := h.DB.Query(r.Context(), `
		SELECT id::text, source_slug, price_inr, source_url, affiliate_url, in_stock
		FROM product_listings
		WHERE cluster_id = $1
		ORDER BY in_stock DESC, price_inr ASC`, id)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var l ProductListing
			var listingID string
			if err := rows.Scan(&listingID, &l.Source, &l.PriceINR, &l.SourceURL, &l.AffiliateURL, &l.InStock); err != nil {
				continue
			}
			l.ListingID = listingID
			if p.BestListing == nil && l.InStock {
				bl := l
				p.BestListing = &bl
			} else {
				p.OtherListings = append(p.OtherListings, l)
			}
		}
	}

	JSON(w, http.StatusOK, map[string]any{"product": p})
}

// NewProducts handles GET /api/products/new
func (h *Handler) NewProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT pc.id, pc.canonical_name, pc.slug, b.name,
		       pc.category, pc.best_price_inr, pc.best_price_per_mg,
		       pc.concentration_type, pc.image_url,
		       to_char(pc.first_seen_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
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
		ID              string   `json:"id"`
		Name            string   `json:"name"`
		Slug            string   `json:"slug"`
		Brand           string   `json:"brand"`
		Category        string   `json:"category"`
		BestPrice       *float64 `json:"best_price_inr"`
		BestPricePerMg  *float64 `json:"best_price_per_mg"`
		PricePerMgBasis string   `json:"price_per_mg_basis"`
		ImageURL        *string  `json:"image_url"`
		FirstSeenAt     string   `json:"first_seen_at"`
	}

	products := []newProduct{}
	for rows.Next() {
		var p newProduct
		var concType string
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Slug, &p.Brand,
			&p.Category, &p.BestPrice, &p.BestPricePerMg,
			&concType, &p.ImageURL, &p.FirstSeenAt,
		); err == nil {
			p.PricePerMgBasis = pmgBasis(concType)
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
