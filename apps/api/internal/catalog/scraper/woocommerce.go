package scraper

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

// WooCommerce is a generic scraper for WooCommerce stores.
// ItsHemp, Magiccann, and Cure By Design all run WooCommerce.
type WooCommerce struct {
	source        string
	allowedDomain string
	shopURL       string       // entry point e.g. "https://magiccann.in/shop/"
	brandSlug     string       // known brand (empty for multi-brand stores)
	productPath   string       // URL path segment identifying product pages e.g. "/product/"
	userAgent     string
	rateLimitMS   int
}

type WooCommerceConfig struct {
	Source        string
	AllowedDomain string
	ShopURL       string
	BrandSlug     string
	ProductPath   string // defaults to "/product/"
	UserAgent     string
	RateLimitMS   int
}

func NewWooCommerce(cfg WooCommerceConfig) *WooCommerce {
	if cfg.ProductPath == "" {
		cfg.ProductPath = "/product/"
	}
	return &WooCommerce{
		source:        cfg.Source,
		allowedDomain: cfg.AllowedDomain,
		shopURL:       cfg.ShopURL,
		brandSlug:     cfg.BrandSlug,
		productPath:   cfg.ProductPath,
		userAgent:     cfg.UserAgent,
		rateLimitMS:   cfg.RateLimitMS,
	}
}

func (s *WooCommerce) Source() string { return s.source }

func (s *WooCommerce) ScrapeAll(ctx context.Context, onProduct func(RawProduct) error) error {
	listing := s.newCollector()
	detail := listing.Clone()
	var firstErr error

	listing.OnHTML("li.product", func(e *colly.HTMLElement) {
		href := e.ChildAttr("a[href*='"+s.productPath+"']", "href")
		if href == "" {
			href = e.ChildAttr("a.woocommerce-LoopProduct-link", "href")
		}
		if href == "" {
			return
		}
		url := e.Request.AbsoluteURL(href)
		if err := detail.Visit(url); err != nil && err != colly.ErrAlreadyVisited {
			slog.Warn("woo: skip product", "url", url, "err", err)
		}
	})

	// Pagination
	listing.OnHTML("a.next.page-numbers", func(e *colly.HTMLElement) {
		next := e.Request.AbsoluteURL(e.Attr("href"))
		if err := e.Request.Visit(next); err != nil && err != colly.ErrAlreadyVisited {
			slog.Warn("woo: pagination", "url", next, "err", err)
		}
	})

	detail.OnHTML("div.product", func(e *colly.HTMLElement) {
		p := s.extractDetail(e)
		if p.Name == "" {
			return
		}
		if firstErr == nil {
			firstErr = onProduct(p)
		}
	})

	listing.OnError(func(r *colly.Response, err error) {
		slog.Warn("woo: listing error", "source", s.source, "url", r.Request.URL, "status", r.StatusCode)
	})
	detail.OnError(func(r *colly.Response, err error) {
		slog.Warn("woo: detail error", "source", s.source, "url", r.Request.URL, "status", r.StatusCode)
	})

	if err := listing.Visit(s.shopURL); err != nil {
		return fmt.Errorf("woo %s: start: %w", s.source, err)
	}
	listing.Wait()
	detail.Wait()
	return firstErr
}

func (s *WooCommerce) ScrapeOne(ctx context.Context, url string) (RawProduct, error) {
	c := s.newCollector()
	var result RawProduct
	var found bool

	c.OnHTML("div.product", func(e *colly.HTMLElement) {
		result = s.extractDetail(e)
		result.SourceURL = url
		found = true
	})

	if err := c.Visit(url); err != nil {
		return RawProduct{}, fmt.Errorf("woo %s: visit %s: %w", s.source, url, err)
	}
	c.Wait()

	if !found {
		return RawProduct{}, fmt.Errorf("woo %s: no product at %s", s.source, url)
	}
	return result, nil
}

func (s *WooCommerce) extractDetail(e *colly.HTMLElement) RawProduct {
	price := strings.TrimSpace(e.ChildText("ins .woocommerce-Price-amount"))
	if price == "" {
		price = strings.TrimSpace(e.ChildText(".woocommerce-Price-amount"))
	}

	brandSlug := s.brandSlug
	if brandSlug == "" {
		// Try to extract from product meta brand link
		href := e.ChildAttr(".product_meta a[href*='/brand/']", "href")
		if href != "" {
			parts := strings.Split(strings.Trim(href, "/"), "/")
			if len(parts) >= 2 {
				brandSlug = parts[len(parts)-1]
			}
		}
	}

	imageURL := e.ChildAttr(".woocommerce-product-gallery__image a img", "src")
	if imageURL == "" {
		imageURL = e.ChildAttr(".woocommerce-product-gallery img", "src")
	}

	coaURL := ""
	e.ForEach("a[href]", func(_ int, el *colly.HTMLElement) {
		if coaURL != "" {
			return
		}
		href := strings.ToLower(el.Attr("href"))
		if strings.Contains(href, "drive.google.com") ||
			strings.Contains(href, "/coa") || strings.Contains(href, "coa.pdf") {
			coaURL = el.Attr("href")
		}
	})

	attrs := map[string]string{}
	e.ForEach("table.woocommerce-product-attributes tr", func(_ int, row *colly.HTMLElement) {
		k := strings.TrimSpace(row.ChildText("th"))
		v := strings.TrimSpace(row.ChildText("td"))
		if k != "" && v != "" {
			attrs[strings.ToLower(k)] = v
		}
	})

	shortDesc := strings.TrimSpace(e.ChildText(".woocommerce-product-details__short-description"))
	fullDesc := strings.TrimSpace(e.ChildText("#tab-description"))
	description := shortDesc
	if fullDesc != "" && fullDesc != shortDesc {
		description = shortDesc + "\n\n" + fullDesc
	}

	return RawProduct{
		SourceSlug:  s.source,
		SourceURL:   e.Request.URL.String(),
		SourceSKU:   strings.TrimSpace(e.ChildText(".product_meta .sku")),
		Name:        strings.TrimSpace(e.ChildText("h1.product_title")),
		Brand:       brandSlug,
		Price:       price,
		Description: description,
		ImageURL:    imageURL,
		Category:    strings.TrimSpace(e.ChildText(".product_meta .posted_in a")),
		RawData: map[string]any{
			"attrs":    attrs,
			"coa_url":  coaURL,
			"in_stock": e.ChildText(".stock.out-of-stock") == "",
		},
	}
}

func (s *WooCommerce) newCollector() *colly.Collector {
	c := colly.NewCollector(
		colly.AllowedDomains(s.allowedDomain, "www."+s.allowedDomain),
		colly.UserAgent(s.userAgent),
		colly.Async(true),
	)
	_ = c.Limit(&colly.LimitRule{
		DomainGlob:  "*" + s.allowedDomain + "*",
		Delay:       time.Duration(s.rateLimitMS) * time.Millisecond,
		RandomDelay: time.Duration(s.rateLimitMS/2) * time.Millisecond,
		Parallelism: 2,
	})
	return c
}
