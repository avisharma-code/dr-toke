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
	cannabrylBase    = "https://www.cannabryl.com"
	cannabrylListing = "https://www.cannabryl.com/products/"
	cannabrylDomain  = "cannabryl.com"
)

// Cannabryl is a custom-platform scraper for cannabryl.com (Indogenix Biosciences LLP).
// Products are THC-dominant/prescription-required — flagged in RawData.
type Cannabryl struct {
	userAgent   string
	rateLimitMS int
}

func NewCannabryl(userAgent string, rateLimitMS int) *Cannabryl {
	return &Cannabryl{userAgent: userAgent, rateLimitMS: rateLimitMS}
}

func (s *Cannabryl) Source() string { return "cannabryl" }

func (s *Cannabryl) ScrapeAll(ctx context.Context, onProduct func(RawProduct) error) error {
	listing := s.newCollector()
	detail := listing.Clone()
	var firstErr error

	// Listing page: cards have <a href="/products/[slug]"> with <h6> title
	listing.OnHTML("a[href^='/products/']", func(e *colly.HTMLElement) {
		href := e.Attr("href")
		if href == "/products/" || strings.Contains(href, "category") || strings.Contains(href, "disease") {
			return
		}
		url := cannabrylBase + href
		if err := detail.Visit(url); err != nil && err != colly.ErrAlreadyVisited {
			slog.Warn("cannabryl: skip", "url", url, "err", err)
		}
	})

	detail.OnHTML("body", func(e *colly.HTMLElement) {
		p := s.extractDetail(e)
		if p.Name == "" {
			return
		}
		if firstErr == nil {
			firstErr = onProduct(p)
		}
	})

	listing.OnError(func(r *colly.Response, err error) {
		slog.Warn("cannabryl: listing error", "url", r.Request.URL, "status", r.StatusCode)
	})
	detail.OnError(func(r *colly.Response, err error) {
		slog.Warn("cannabryl: detail error", "url", r.Request.URL, "status", r.StatusCode)
	})

	if err := listing.Visit(cannabrylListing); err != nil {
		return fmt.Errorf("cannabryl: start: %w", err)
	}
	listing.Wait()
	detail.Wait()
	return firstErr
}

func (s *Cannabryl) ScrapeOne(ctx context.Context, url string) (RawProduct, error) {
	c := s.newCollector()
	var result RawProduct
	var found bool

	c.OnHTML("body", func(e *colly.HTMLElement) {
		result = s.extractDetail(e)
		result.SourceURL = url
		found = true
	})

	if err := c.Visit(url); err != nil {
		return RawProduct{}, fmt.Errorf("cannabryl: visit %s: %w", url, err)
	}
	c.Wait()

	if !found || result.Name == "" {
		return RawProduct{}, fmt.Errorf("cannabryl: no product at %s", url)
	}
	return result, nil
}

func (s *Cannabryl) extractDetail(e *colly.HTMLElement) RawProduct {
	// Title: h1 or h2 on product page, h6 on listing cards
	title := strings.TrimSpace(e.ChildText("h1"))
	if title == "" {
		title = strings.TrimSpace(e.ChildText("h2"))
	}

	// Price: look for ₹ text
	price := ""
	e.ForEach("p, span, div", func(_ int, el *colly.HTMLElement) {
		if price != "" {
			return
		}
		t := strings.TrimSpace(el.Text)
		if strings.Contains(t, "₹") && len(t) < 30 {
			price = t
		}
	})

	// Image: CDN is indogenix.b-cdn.net
	imageURL := e.ChildAttr("img[src*='indogenix.b-cdn.net']", "src")
	if imageURL == "" {
		imageURL = e.ChildAttr("img[src*='b-cdn.net']", "src")
	}

	// Description: longest paragraph
	desc := ""
	e.ForEach("p", func(_ int, el *colly.HTMLElement) {
		t := strings.TrimSpace(el.Text)
		if len(t) > len(desc) {
			desc = t
		}
	})

	url := e.Request.URL.String()

	return RawProduct{
		SourceSlug:  s.Source(),
		SourceURL:   url,
		Name:        title,
		Brand:       "cannabryl",
		Price:       price,
		Description: desc,
		ImageURL:    imageURL,
		RawData: map[string]any{
			// All Cannabryl products require prescription (THC-dominant)
			"prescription_required": true,
			"in_stock":              true,
		},
	}
}

func (s *Cannabryl) newCollector() *colly.Collector {
	c := colly.NewCollector(
		colly.AllowedDomains(cannabrylDomain, "www."+cannabrylDomain),
		colly.UserAgent(s.userAgent),
		colly.Async(true),
	)
	_ = c.Limit(&colly.LimitRule{
		DomainGlob:  "*" + cannabrylDomain + "*",
		Delay:       time.Duration(s.rateLimitMS) * time.Millisecond,
		RandomDelay: time.Duration(s.rateLimitMS/2) * time.Millisecond,
		Parallelism: 1,
	})
	return c
}
