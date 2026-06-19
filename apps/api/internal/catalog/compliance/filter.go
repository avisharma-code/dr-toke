package compliance

import (
	"regexp"
	"strings"
)

type Result struct {
	Pass   bool
	Queue  bool   // true = needs human review
	Reason string // review_reason enum value
	Detail string
}

type Filter struct {
	approvedBrands map[string]bool // brand slugs
}

func New(approvedBrands []string) *Filter {
	m := make(map[string]bool, len(approvedBrands))
	for _, b := range approvedBrands {
		m[b] = true
	}
	return &Filter{approvedBrands: m}
}

func (f *Filter) Check(brandSlug, name, description string, priceINR, pricePMG float64) Result {
	// Unknown brand → queue for review
	if brandSlug == "" || !f.approvedBrands[brandSlug] {
		return Result{Queue: true, Reason: "unknown_brand", Detail: "brand not in approved list: " + brandSlug}
	}

	combined := strings.ToLower(name + " " + description)

	// Service/event listings (retreats, workshops, consultations) scraped from
	// marketplace "experiences" sections are not products — a ₹4-lakh retreat
	// must never appear in a product catalogue. Name-based, hidden.
	if m := reServiceListing.FindString(strings.ToLower(name)); m != "" {
		return Result{Pass: false, Reason: "compliance_uncertain", Detail: "service/event listing, not a product: " + m}
	}

	// Hard block: genuinely non-compliant medical/illegal claims. Stays hidden.
	if m := reHardBlock.FindString(combined); m != "" {
		return Result{Pass: false, Reason: "compliance_uncertain", Detail: "prohibited claim: " + m}
	}

	// Soft: ordinary cannabis vocabulary ("marijuana", "ganja", "psychoactive").
	// These are not violations on a cannabis-education catalogue — flag for a
	// human to skim, but keep the product visible.
	if m := reReviewTerms.FindString(combined); m != "" {
		return Result{Queue: true, Reason: "terminology_review", Detail: "review terminology: " + m}
	}

	// Price anomaly — queue for review
	if priceINR > 0 && pricePMG > 0 {
		if pricePMG < 0.10 {
			return Result{Queue: true, Reason: "price_anomaly", Detail: "₹/mg suspiciously low"}
		}
		if pricePMG > 100 {
			return Result{Queue: true, Reason: "price_anomaly", Detail: "₹/mg suspiciously high"}
		}
	}

	return Result{Pass: true}
}

// reHardBlock: bogus medical claims / explicit illegal-sale language. Blocked.
var reHardBlock = regexp.MustCompile(`(?i)\b(?:cures?\s+(?:cancer|diabetes|covid|hiv|aids|tumou?rs?)|reverses?\s+(?:cancer|diabetes|disease|ageing|aging)|guaranteed\s+high|get\s+you\s+high|cure[- ]all|miracle\s+cure)\b`)

// reReviewTerms: ordinary cannabis vocabulary. Routed to review, NOT hidden.
var reReviewTerms = regexp.MustCompile(`(?i)\b(?:marijuana|ganja|charas|weed|psychoactive|get\s+high|stoned|recreational\s+high)\b`)

// reServiceListing: events/services that marketplaces list alongside products.
// Matched against the NAME only. ("class" alone is avoided — "world-class".)
var reServiceListing = regexp.MustCompile(`(?i)\b(?:retreats?|workshops?|consultations?|masterclass(?:es)?|webinars?|immersions?|yoga\s+(?:class(?:es)?|session|flow)|meditation\s+(?:class(?:es)?|flow|session|teacher)|online\s+class(?:es)?|day\s+retreat|booking|art\s+relaxation|diet\s+consultation|coaching\s+session|teacher\s+training|training\s+course|course\s+fees?|festival|tickets?|sound\s+healing|handpan|hand\s+drum|instrument|dummy\s+product)\b`)
