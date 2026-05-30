package compliance

import (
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

	// Prohibited keywords — hard block
	combined := strings.ToLower(name + " " + description)
	for _, kw := range prohibitedKeywords {
		if strings.Contains(combined, kw) {
			return Result{Pass: false, Reason: "compliance_uncertain", Detail: "prohibited keyword: " + kw}
		}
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

var prohibitedKeywords = []string{
	"guaranteed high",
	"get high",
	"psychoactive",
	"cures cancer",
	"cures diabetes",
	"reverses",
	"charas",
	"ganja",
	"marijuana",
	"weed",
}
