package scraper

// ItsHemp is a thin wrapper around the generic WooCommerce scraper.
// ItsHemp uses non-standard WooCommerce product URLs (/shop-its/ instead of /product/)
// so we configure the WooCommerce base with the correct path segment.
func NewItsHemp(userAgent string, rateLimitMS int) *WooCommerce {
	return NewWooCommerce(WooCommerceConfig{
		Source:        "itshemp",
		AllowedDomain: "itshemp.in",
		ShopURL:       "https://itshemp.in/shop/",
		BrandSlug:     "", // multi-brand: brand extracted from product_meta links
		ProductPath:   "/shop-its/",
		UserAgent:     userAgent,
		RateLimitMS:   rateLimitMS,
	})
}
