package scraper

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

const itshempBase = "https://itshemp.in"

type ItsHemp struct {
	userAgent     string
	rateLimitMS   int
}

func NewItsHemp(userAgent string, rateLimitMS int) *ItsHemp {
	return &ItsHemp{userAgent: userAgent, rateLimitMS: rateLimitMS}
}

func (s *ItsHemp) Source() string { return "itshemp" }

func (s *ItsHemp) ScrapeAll(ctx context.Context, onProduct func(RawProduct) error) error {
	c := s.newCollector()

	var scrapeErr error
	visited := map[string]bool{}

	// Product listing pages
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		href := e.Attr("href")
		if !strings.Contains(href, "/product/") {
			return
		}
		url := e.Request.AbsoluteURL(href)
		if visited[url] {
			return
		}
		visited[url] = true
		if err := e.Request.Visit(url); err != nil && err != colly.ErrAlreadyVisited {
			slog.Warn("itshemp: failed to visit product", "url", url, "err", err)
		}
	})

	// Individual product page
	c.OnHTML("div.product", func(e *colly.HTMLElement) {
		p := RawProduct{
			SourceSlug:  s.Source(),
			SourceURL:   e.Request.URL.String(),
			Name:        strings.TrimSpace(e.ChildText("h1.product_title")),
			Brand:       strings.TrimSpace(e.ChildText("span.brand")),
			Price:       strings.TrimSpace(e.ChildText("span.woocommerce-Price-amount")),
			Description: strings.TrimSpace(e.ChildText("div.woocommerce-product-details__short-description")),
			ImageURL:    e.ChildAttr("img.wp-post-image", "src"),
			Category:    strings.TrimSpace(e.ChildText("span.posted_in a")),
		}

		if p.Name == "" {
			return
		}

		if err := onProduct(p); err != nil {
			scrapeErr = err
		}
	})

	c.OnError(func(r *colly.Response, err error) {
		slog.Warn("itshemp: scrape error", "url", r.Request.URL, "status", r.StatusCode, "err", err)
	})

	startURL := fmt.Sprintf("%s/shop/", itshempBase)
	if err := c.Visit(startURL); err != nil {
		return fmt.Errorf("itshemp: visit shop: %w", err)
	}
	c.Wait()

	return scrapeErr
}

func (s *ItsHemp) ScrapeOne(ctx context.Context, url string) (RawProduct, error) {
	c := s.newCollector()
	var result RawProduct
	var found bool

	c.OnHTML("div.product", func(e *colly.HTMLElement) {
		result = RawProduct{
			SourceSlug:  s.Source(),
			SourceURL:   url,
			Name:        strings.TrimSpace(e.ChildText("h1.product_title")),
			Brand:       strings.TrimSpace(e.ChildText("span.brand")),
			Price:       strings.TrimSpace(e.ChildText("span.woocommerce-Price-amount")),
			Description: strings.TrimSpace(e.ChildText("div.woocommerce-product-details__short-description")),
			ImageURL:    e.ChildAttr("img.wp-post-image", "src"),
			Category:    strings.TrimSpace(e.ChildText("span.posted_in a")),
		}
		found = true
	})

	if err := c.Visit(url); err != nil {
		return RawProduct{}, fmt.Errorf("itshemp: visit %s: %w", url, err)
	}
	c.Wait()

	if !found {
		return RawProduct{}, fmt.Errorf("itshemp: product not found at %s", url)
	}
	return result, nil
}

func (s *ItsHemp) newCollector() *colly.Collector {
	c := colly.NewCollector(
		colly.AllowedDomains("itshemp.in", "www.itshemp.in"),
		colly.UserAgent(s.userAgent),
		colly.Async(true),
	)
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*itshemp.in*",
		Delay:       time.Duration(s.rateLimitMS) * time.Millisecond,
		Parallelism: 2,
	})
	return c
}
