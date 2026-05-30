package scraper

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

const (
	itshempBase    = "https://itshemp.in"
	itshempShop    = "https://itshemp.in/shop/"
	itshempAllowed = "itshemp.in"
)

type ItsHemp struct {
	userAgent   string
	rateLimitMS int
}

func NewItsHemp(userAgent string, rateLimitMS int) *ItsHemp {
	return &ItsHemp{userAgent: userAgent, rateLimitMS: rateLimitMS}
}

func (s *ItsHemp) Source() string { return "itshemp" }

// ScrapeAll crawls the full shop, paginating through all pages.
// For each product URL found in listings, visits the product detail page and
// calls onProduct with the extracted RawProduct.
func (s *ItsHemp) ScrapeAll(ctx context.Context, onProduct func(RawProduct) error) error {
	listing := s.newCollector()
	detail := listing.Clone()

	var firstErr error

	// On listing pages: collect product URLs + basic data, visit detail pages
	listing.OnHTML("li.product", func(e *colly.HTMLElement) {
		// Product link — first <a> pointing to /shop-its/
		href := e.ChildAttr("a[href*='/shop-its/']", "href")
		if href == "" {
			return
		}
		url := e.Request.AbsoluteURL(href)

		if err := detail.Visit(url); err != nil && err != colly.ErrAlreadyVisited {
			slog.Warn("itshemp: skip product", "url", url, "err", err)
		}
	})

	// Pagination: follow next-page links
	listing.OnHTML("a.next.page-numbers", func(e *colly.HTMLElement) {
		next := e.Request.AbsoluteURL(e.Attr("href"))
		if err := e.Request.Visit(next); err != nil && err != colly.ErrAlreadyVisited {
			slog.Warn("itshemp: pagination error", "url", next, "err", err)
		}
	})

	// On detail pages: extract full product data
	detail.OnHTML("div.product", func(e *colly.HTMLElement) {
		p := s.extractDetail(e)
		if p.Name == "" {
			return
		}
		if err := onProduct(p); err != nil && firstErr == nil {
			firstErr = err
		}
	})

	listing.OnError(func(r *colly.Response, err error) {
		slog.Warn("itshemp: listing error", "url", r.Request.URL, "status", r.StatusCode)
	})
	detail.OnError(func(r *colly.Response, err error) {
		slog.Warn("itshemp: detail error", "url", r.Request.URL, "status", r.StatusCode)
	})

	if err := listing.Visit(itshempShop); err != nil {
		return fmt.Errorf("itshemp: start crawl: %w", err)
	}
	listing.Wait()
	detail.Wait()

	return firstErr
}

func (s *ItsHemp) ScrapeOne(ctx context.Context, url string) (RawProduct, error) {
	c := s.newCollector()
	var result RawProduct
	var found bool

	c.OnHTML("div.product", func(e *colly.HTMLElement) {
		result = s.extractDetail(e)
		result.SourceURL = url
		found = true
	})

	if err := c.Visit(url); err != nil {
		return RawProduct{}, fmt.Errorf("itshemp: visit %s: %w", url, err)
	}
	c.Wait()

	if !found {
		return RawProduct{}, fmt.Errorf("itshemp: no product found at %s", url)
	}
	return result, nil
}

func (s *ItsHemp) extractDetail(e *colly.HTMLElement) RawProduct {
	// Price: prefer sale price, fall back to regular
	price := strings.TrimSpace(e.ChildText("ins .woocommerce-Price-amount"))
	if price == "" {
		price = strings.TrimSpace(e.ChildText(".woocommerce-Price-amount"))
	}

	// Brand: from product meta link href e.g. /brand/boheco/
	brandSlug := ""
	e.ForEach(".product_meta a[href*='/brand/']", func(_ int, el *colly.HTMLElement) {
		if brandSlug != "" {
			return
		}
		href := el.Attr("href")
		// extract slug from /brand/boheco/ → "boheco"
		parts := strings.Split(strings.Trim(href, "/"), "/")
		if len(parts) >= 2 {
			brandSlug = parts[len(parts)-1]
		}
	})

	// Category from product meta
	category := strings.TrimSpace(e.ChildText(".product_meta .posted_in a"))

	// Main image
	imageURL := e.ChildAttr(".woocommerce-product-gallery__image a img", "src")
	if imageURL == "" {
		imageURL = e.ChildAttr(".woocommerce-product-gallery img", "src")
	}

	// COA link — Google Drive or anything with "coa" in path
	coaURL := ""
	e.ForEach("a[href]", func(_ int, el *colly.HTMLElement) {
		if coaURL != "" {
			return
		}
		href := strings.ToLower(el.Attr("href"))
		if strings.Contains(href, "drive.google.com") ||
			strings.Contains(href, "/coa") ||
			strings.Contains(href, "coa.pdf") {
			coaURL = el.Attr("href")
		}
	})

	// SKU
	sku := strings.TrimSpace(e.ChildText(".product_meta .sku"))

	// Stock
	inStock := e.ChildText(".stock.out-of-stock") == ""

	// Short description + full description combined
	shortDesc := strings.TrimSpace(e.ChildText(".woocommerce-product-details__short-description"))
	fullDesc := strings.TrimSpace(e.ChildText("#tab-description"))
	description := shortDesc
	if fullDesc != "" && fullDesc != shortDesc {
		description = shortDesc + "\n\n" + fullDesc
	}

	// Attributes table — extract key/value pairs into RawData
	attrs := map[string]string{}
	e.ForEach("table.woocommerce-product-attributes tr", func(_ int, row *colly.HTMLElement) {
		k := strings.TrimSpace(row.ChildText("th"))
		v := strings.TrimSpace(row.ChildText("td"))
		if k != "" && v != "" {
			attrs[strings.ToLower(k)] = v
		}
	})

	rawData := map[string]any{
		"attrs":    attrs,
		"coa_url":  coaURL,
		"in_stock": inStock,
		"sku":      sku,
	}

	return RawProduct{
		SourceSlug:  s.Source(),
		SourceURL:   e.Request.URL.String(),
		SourceSKU:   sku,
		Name:        strings.TrimSpace(e.ChildText("h1.product_title")),
		Brand:       brandSlug,
		Price:       price,
		Description: description,
		ImageURL:    imageURL,
		Category:    category,
		RawData:     rawData,
	}
}

func (s *ItsHemp) newCollector() *colly.Collector {
	c := colly.NewCollector(
		colly.AllowedDomains(itshempAllowed, "www."+itshempAllowed),
		colly.UserAgent(s.userAgent),
		colly.Async(true),
	)
	_ = c.Limit(&colly.LimitRule{
		DomainGlob:  "*" + itshempAllowed + "*",
		Delay:       time.Duration(s.rateLimitMS) * time.Millisecond,
		RandomDelay: time.Duration(s.rateLimitMS/2) * time.Millisecond,
		Parallelism: 2,
	})
	return c
}
