package scraper

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Shopify handles any Shopify storefront via the public /products.json API.
// Works for direct brand stores AND multi-brand aggregators.
// For aggregators, VendorMap maps Shopify vendor names → our brand slugs.
type Shopify struct {
	source      string
	domain      string
	brandSlug   string            // set for single-brand stores
	vendorMap   map[string]string // shopify vendor → brand slug, for aggregators
	userAgent   string
	rateLimitMS int
	client      *http.Client
}

type ShopifyConfig struct {
	Source      string
	Domain      string
	BrandSlug   string            // for single-brand direct store
	VendorMap   map[string]string // for aggregators: vendor name → brand slug
	UserAgent   string
	RateLimitMS int
}

func NewShopify(cfg ShopifyConfig) *Shopify {
	return &Shopify{
		source:      cfg.Source,
		domain:      strings.TrimRight(cfg.Domain, "/"),
		brandSlug:   cfg.BrandSlug,
		vendorMap:   cfg.VendorMap,
		userAgent:   cfg.UserAgent,
		rateLimitMS: cfg.RateLimitMS,
		client:      &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *Shopify) Source() string { return s.source }

// shopifyProduct mirrors the Shopify /products.json product shape.
type shopifyProduct struct {
	ID          int64            `json:"id"`
	Title       string           `json:"title"`
	Handle      string           `json:"handle"`
	BodyHTML    string           `json:"body_html"`
	Vendor      string           `json:"vendor"`
	ProductType string           `json:"product_type"`
	Tags        []string         `json:"tags"`
	Variants    []shopifyVariant `json:"variants"`
	Images      []shopifyImage   `json:"images"`
}

type shopifyVariant struct {
	ID                int64  `json:"id"`
	Title             string `json:"title"`
	Price             string `json:"price"`
	SKU               string `json:"sku"`
	InventoryQuantity int    `json:"inventory_quantity"`
	InventoryPolicy   string `json:"inventory_policy"`
}

type shopifyImage struct {
	Src string `json:"src"`
}

type shopifyPage struct {
	Products []shopifyProduct `json:"products"`
}

func (s *Shopify) ScrapeAll(ctx context.Context, onProduct func(RawProduct) error) error {
	page := 1
	total := 0

	for {
		url := fmt.Sprintf("https://%s/products.json?limit=250&page=%d", s.domain, page)
		products, err := s.fetchPage(ctx, url)
		if err != nil {
			return fmt.Errorf("shopify %s page %d: %w", s.source, page, err)
		}
		if len(products) == 0 {
			break
		}

		for _, p := range products {
			raws := s.toRawProducts(p)
			for _, raw := range raws {
				if raw.Name == "" {
					continue
				}
				if err := onProduct(raw); err != nil {
					return err
				}
				total++
			}
		}

		slog.Debug("shopify page done", "source", s.source, "page", page, "products", len(products))

		if len(products) < 250 {
			break // last page
		}
		page++
		time.Sleep(time.Duration(s.rateLimitMS) * time.Millisecond)
	}

	slog.Info("shopify scrape done", "source", s.source, "total_variants", total)
	return nil
}

func (s *Shopify) ScrapeOne(ctx context.Context, url string) (RawProduct, error) {
	// For Shopify, derive handle from URL and call /products/{handle}.json
	parts := strings.Split(strings.TrimRight(url, "/"), "/")
	handle := parts[len(parts)-1]
	apiURL := fmt.Sprintf("https://%s/products/%s.json", s.domain, handle)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return RawProduct{}, err
	}
	req.Header.Set("User-Agent", s.userAgent)

	resp, err := s.client.Do(req)
	if err != nil {
		return RawProduct{}, err
	}
	defer resp.Body.Close()

	var wrapper struct {
		Product shopifyProduct `json:"product"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return RawProduct{}, err
	}

	raws := s.toRawProducts(wrapper.Product)
	if len(raws) == 0 {
		return RawProduct{}, fmt.Errorf("no variants found for %s", url)
	}
	return raws[0], nil
}

// toRawProducts creates one RawProduct per variant (each variant may have
// different mg/volume/price and deserves its own ₹/mg computation).
func (s *Shopify) toRawProducts(p shopifyProduct) []RawProduct {
	if len(p.Variants) == 0 {
		return nil
	}

	brandSlug := s.brandSlug
	if brandSlug == "" && s.vendorMap != nil {
		// Aggregator mode: look up vendor name
		brandSlug = s.vendorMap[p.Vendor]
		if brandSlug == "" {
			// Try normalised vendor name
			brandSlug = s.vendorMap[strings.ToLower(p.Vendor)]
		}
	}
	if brandSlug == "" {
		// Fall back to slugified vendor name — compliance filter will handle unknown brands
		brandSlug = slugifyVendor(p.Vendor)
	}

	imageURL := ""
	if len(p.Images) > 0 {
		imageURL = p.Images[0].Src
	}

	desc := stripHTML(p.BodyHTML)
	tags := strings.Join(p.Tags, ", ")
	rawData := map[string]any{
		"shopify_id":   p.ID,
		"handle":       p.Handle,
		"product_type": p.ProductType,
		"tags":         p.Tags,
		"vendor":       p.Vendor,
	}

	var out []RawProduct
	for _, v := range p.Variants {
		// Build a name that includes variant title if it adds info (not just "Default Title")
		name := p.Title
		if v.Title != "" && v.Title != "Default Title" {
			name = p.Title + " - " + v.Title
		}

		rd := copyMap(rawData)
		rd["variant_id"] = v.ID
		rd["variant_title"] = v.Title
		rd["sku"] = v.SKU

		inStock := v.InventoryQuantity > 0 || v.InventoryPolicy == "continue"
		rd["in_stock"] = inStock

		out = append(out, RawProduct{
			SourceSlug: s.source,
			// CRITICAL: the variant id is part of the URL. raw_products upserts
			// on (source_slug, source_url) — without this, every variant of a
			// product overwrites the same row, leaving one row with the name of
			// one size and the PRICE of another (a 15ml/4500mg listing showing
			// the 3ml ₹999 price). ?variant= is also Shopify's canonical
			// deep-link, so the stored URL opens the right size for buyers.
			SourceURL:   fmt.Sprintf("https://%s/products/%s?variant=%d", s.domain, p.Handle, v.ID),
			SourceSKU:   v.SKU,
			Name:        name,
			Brand:       brandSlug,
			Price:       "₹" + v.Price,
			Description: desc + "\n\nTags: " + tags,
			ImageURL:    imageURL,
			Category:    p.ProductType,
			RawData:     rd,
		})
	}
	return out
}

func (s *Shopify) fetchPage(ctx context.Context, url string) ([]shopifyProduct, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", s.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var page shopifyPage
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	return page.Products, nil
}

var reHTMLTags = regexp.MustCompile(`<[^>]+>`)
var reSpaces = regexp.MustCompile(`\s+`)

func stripHTML(s string) string {
	s = reHTMLTags.ReplaceAllString(s, " ")
	s = reSpaces.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func slugifyVendor(vendor string) string {
	s := strings.ToLower(vendor)
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func copyMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
