package api

import (
	"net/http"
)

// CompareItem is the slim row for the /compare table — every comparable
// product in one payload, client-side sorted/filtered (the table is the
// product, like compareproteinprices.com).
type CompareItem struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Brand        string   `json:"brand"`
	BrandSlug    string   `json:"brand_slug"`
	Verified     bool     `json:"verified"`
	Category     string   `json:"category"`
	ExtractType  string   `json:"extract_type"`
	CBDMg        *float64 `json:"cbd_mg"`
	THCMg        *float64 `json:"thc_mg"`
	TotalMg      *float64 `json:"total_mg"`
	Basis        string   `json:"basis"` // cbd | thc | total
	VolumeML     *float64 `json:"volume_ml"`
	WeightG      *float64 `json:"weight_g"`
	PriceINR     float64  `json:"price_inr"`
	CBDPmg       *float64 `json:"cbd_pmg"`
	THCPmg       *float64 `json:"thc_pmg"`
	BestPmg      float64  `json:"best_pmg"`
	Rx           bool     `json:"rx"`
	ListingID    *string  `json:"listing_id"`
	SourceSlug   *string  `json:"source"`
	SourceURL    *string  `json:"source_url"`
	AffiliateURL *string  `json:"affiliate_url"`
}

// CompareList handles GET /api/compare — all in-stock, priced, ₹/mg-comparable
// human products in one slim payload.
func (h *Handler) CompareList(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT
			pc.id, pc.canonical_name, b.name, b.slug, pc.brand_verified,
			pc.category, pc.extract_type,
			pc.cbd_mg, pc.thc_mg, pc.total_cannabinoids_mg, pc.concentration_type,
			pc.volume_ml, pc.weight_g,
			pc.best_price_inr, pc.cbd_price_per_mg, pc.thc_price_per_mg,
			pc.best_price_per_mg, pc.prescription_required,
			pl.id, pl.source_slug, pl.source_url, pl.affiliate_url
		FROM product_clusters pc
		JOIN brands b ON b.id = pc.brand_id
		LEFT JOIN product_listings pl
			ON pl.cluster_id = pc.id AND pl.source_slug = pc.best_source_slug
		WHERE pc.in_stock = true
		  AND pc.best_price_inr > 0
		  AND pc.best_price_per_mg IS NOT NULL
		  AND pc.category NOT IN ('pet','apparel')
		  AND NOT (pc.categories && ARRAY['pet','apparel']::text[])
		ORDER BY pc.best_price_per_mg ASC`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	items := []CompareItem{}
	for rows.Next() {
		var it CompareItem
		if err := rows.Scan(
			&it.ID, &it.Name, &it.Brand, &it.BrandSlug, &it.Verified,
			&it.Category, &it.ExtractType,
			&it.CBDMg, &it.THCMg, &it.TotalMg, &it.Basis,
			&it.VolumeML, &it.WeightG,
			&it.PriceINR, &it.CBDPmg, &it.THCPmg,
			&it.BestPmg, &it.Rx,
			&it.ListingID, &it.SourceSlug, &it.SourceURL, &it.AffiliateURL,
		); err == nil {
			items = append(items, it)
		}
	}

	var lastUpdated string
	_ = h.DB.QueryRow(r.Context(),
		`SELECT to_char(max(updated_at), 'YYYY-MM-DD"T"HH24:MI:SS"Z"') FROM product_clusters`,
	).Scan(&lastUpdated)

	JSON(w, http.StatusOK, map[string]any{
		"items":        items,
		"total":        len(items),
		"last_updated": lastUpdated,
	})
}
