package scraper

import "fmt"

// vendorMaps maps well-known Shopify vendor names → our brand slugs
// for aggregator stores. Case-sensitive matching is tried first,
// then lower-case normalisation in the Shopify scraper.
var cbdStoreVendorMap = map[string]string{
	"BOHECO":              "boheco",
	"Boheco":              "boheco",
	"Cannazo India":       "cannazo-india",
	"Cure By Design":      "cure-by-design",
	"Indie Extracts":      "indie-extracts",
	"The Trost":           "the-trost",
	"Awshad":              "awshad",
	"Noigra":              "noigra",
	"Wholeleaf":           "wholeleaf",
	"Magiccann":           "magiccann",
	"Magiccann ":          "magiccann",
	"Qurist":              "qurist",
	"MediCann":            "medicann",
	"Medicann":            "medicann",
	"Monks Hemp":          "monks-hemp",
	"Monk's Hemp":         "monks-hemp",
	"India Hemp Organics": "india-hemp-organics",
	"Health Horizons":     "health-horizons",
	"Hemp Tribe":          "hemp-tribe",
	"Hempbuti":            "hempbuti",
	"Ananta Hemp Works":   "ananta-hemp-works",
}

var cbdShopVendorMap = map[string]string{
	"Qurist":              "qurist",
	"Magiccann":           "magiccann",
	"Cannazo":             "cannazo-india",
	"Cannazo India":       "cannazo-india",
	"Polyherbs":           "polyherbs",
	"Medicann":            "medicann",
	"MediCann":            "medicann",
	"Awshad":              "awshad",
	"Cure By Design":      "cure-by-design",
	"Namaste Organics":    "namaste-organics",
	"Indie Extracts":      "indie-extracts",
	"Cannabryl":           "cannabryl",
	"Monks Hemp":          "monks-hemp",
	"Monk's Hemp":         "monks-hemp",
	"Hampa":               "hampa",
	"Calmosis":            "calmosis",
}

// New returns the correct Scraper implementation for the given source slug,
// using the configured user agent and rate limit.
func New(sourceSlug, userAgent string, rateLimitMS int) (Scraper, error) {
	switch sourceSlug {
	// ── Direct brand stores ─────────────────────────────────────────────────

	case "boheco":
		return NewShopify(ShopifyConfig{
			Source: "boheco", Domain: "boheco.com",
			BrandSlug: "boheco", UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "indie-extracts":
		return NewShopify(ShopifyConfig{
			Source: "indie-extracts", Domain: "indieextracts.com",
			BrandSlug: "indie-extracts", UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "the-trost":
		return NewShopify(ShopifyConfig{
			Source: "the-trost", Domain: "thetrost.com",
			BrandSlug: "the-trost", UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "india-hemp-organics":
		return NewShopify(ShopifyConfig{
			Source: "india-hemp-organics", Domain: "indiahemporganics.com",
			BrandSlug: "india-hemp-organics", UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "vedi-herbals":
		return NewShopify(ShopifyConfig{
			Source: "vedi-herbals", Domain: "vediherbals.com",
			BrandSlug: "vedi-herbals", UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "india-hemp-and-co":
		return NewShopify(ShopifyConfig{
			Source: "india-hemp-and-co", Domain: "indiahempandco.com",
			BrandSlug: "india-hemp-and-co", UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "hempstrol":
		return NewShopify(ShopifyConfig{
			Source: "hempstrol", Domain: "hempstrol.com",
			BrandSlug: "hempstrol", UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "magiccann":
		return NewWooCommerce(WooCommerceConfig{
			Source: "magiccann", AllowedDomain: "magiccann.in",
			ShopURL: "https://magiccann.in/shop/", BrandSlug: "magiccann",
			UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "cure-by-design":
		return NewWooCommerce(WooCommerceConfig{
			Source: "cure-by-design", AllowedDomain: "curebydesign.in",
			ShopURL: "https://curebydesign.in/shop/", BrandSlug: "cure-by-design",
			UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "cannabryl":
		return NewCannabryl(userAgent, rateLimitMS), nil

	case "itshemp":
		return NewItsHemp(userAgent, rateLimitMS), nil

	// ── Aggregators ─────────────────────────────────────────────────────────

	case "cbdstore":
		return NewShopify(ShopifyConfig{
			Source: "cbdstore", Domain: "cbdstore.in",
			VendorMap: cbdStoreVendorMap, UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "cbdshopofindia":
		return NewShopify(ShopifyConfig{
			Source: "cbdshopofindia", Domain: "cbdshopofindia.com",
			VendorMap: cbdShopVendorMap, UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	case "cannameds":
		return NewShopify(ShopifyConfig{
			Source: "cannameds", Domain: "cannameds.in",
			VendorMap: cbdStoreVendorMap, UserAgent: userAgent, RateLimitMS: rateLimitMS,
		}), nil

	default:
		return nil, fmt.Errorf("no scraper registered for source: %s", sourceSlug)
	}
}
