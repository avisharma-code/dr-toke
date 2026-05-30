package normaliser

import (
	"regexp"
	"strconv"
	"strings"
)

// Normalised is the structured output after processing a RawProduct.
type Normalised struct {
	Name            string
	BrandSlug       string
	Category        string
	ExtractType     string
	CarrierOil      string
	ConcentrationMG float64
	VolumeML        float64
	WeightG         float64
	PriceINR        float64
	PricePerMG      float64
}

var (
	reMG     = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*mg`)
	reML     = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*ml`)
	reG      = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*g\b`)
	rePrice  = regexp.MustCompile(`[\d,]+(?:\.\d+)?`)
)

func ExtractMG(s string) float64 {
	if m := reMG.FindStringSubmatch(s); len(m) > 1 {
		v, _ := strconv.ParseFloat(m[1], 64)
		return v
	}
	return 0
}

func ExtractML(s string) float64 {
	if m := reML.FindStringSubmatch(s); len(m) > 1 {
		v, _ := strconv.ParseFloat(m[1], 64)
		return v
	}
	return 0
}

func ExtractWeightG(s string) float64 {
	if m := reG.FindStringSubmatch(s); len(m) > 1 {
		v, _ := strconv.ParseFloat(m[1], 64)
		return v
	}
	return 0
}

func ExtractPriceINR(raw string) float64 {
	clean := strings.ReplaceAll(raw, "₹", "")
	clean = strings.ReplaceAll(clean, ",", "")
	if m := rePrice.FindString(strings.TrimSpace(clean)); m != "" {
		v, _ := strconv.ParseFloat(m, 64)
		return v
	}
	return 0
}

func ClassifyExtractType(s string) string {
	s = strings.ToLower(s)
	switch {
	case strings.Contains(s, "vijaya"):
		return "vijaya"
	case strings.Contains(s, "full spectrum") || strings.Contains(s, "full-spectrum"):
		return "full_spectrum"
	case strings.Contains(s, "broad spectrum") || strings.Contains(s, "broad-spectrum"):
		return "broad_spectrum"
	case strings.Contains(s, "isolate"):
		return "isolate"
	default:
		return "unknown"
	}
}

func ClassifyCarrierOil(s string) string {
	s = strings.ToLower(s)
	switch {
	case strings.Contains(s, "hemp seed") || strings.Contains(s, "hemp-seed"):
		return "hemp_seed"
	case strings.Contains(s, "mct") || strings.Contains(s, "coconut"):
		return "mct"
	case strings.Contains(s, "sesame") || strings.Contains(s, "til"):
		return "sesame"
	case strings.Contains(s, "olive"):
		return "olive"
	default:
		return "unknown"
	}
}

func ClassifyCategory(name, rawCat string) string {
	s := strings.ToLower(name + " " + rawCat)
	switch {
	case strings.Contains(s, "flower") || strings.Contains(s, "pre-roll") || strings.Contains(s, "smokable"):
		return "smokable"
	case strings.Contains(s, "vape") || strings.Contains(s, "cartridge") || strings.Contains(s, "pen"):
		return "vapeable"
	case strings.Contains(s, "gummy") || strings.Contains(s, "gummies") || strings.Contains(s, "chocolate") ||
		strings.Contains(s, "edible") || strings.Contains(s, "capsule"):
		return "edible"
	case strings.Contains(s, "tincture") || strings.Contains(s, "oil") || strings.Contains(s, "drop"):
		return "tincture"
	case strings.Contains(s, "balm") || strings.Contains(s, "cream") || strings.Contains(s, "topical") ||
		strings.Contains(s, "patch") || strings.Contains(s, "serum"):
		return "topical"
	case strings.Contains(s, "tea") || strings.Contains(s, "beverage") || strings.Contains(s, "drink") ||
		strings.Contains(s, "thandai"):
		return "beverage"
	case strings.Contains(s, "protein") || strings.Contains(s, "seed") || strings.Contains(s, "heart") ||
		strings.Contains(s, "nutrition"):
		return "nutrition"
	case strings.Contains(s, "pet") || strings.Contains(s, "dog") || strings.Contains(s, "cat"):
		return "pet"
	default:
		return "other"
	}
}

func Slugify(s string) string {
	s = strings.ToLower(s)
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// IsPrescriptionRequired returns true for products that require a doctor's
// prescription under state Ayush/Vijaya Extract licensing.
// THC-dominant products, high-THC Vijaya extracts, and RSO pastes qualify.
func IsPrescriptionRequired(name, description string) bool {
	combined := strings.ToLower(name + " " + description)
	for _, kw := range prescriptionKeywords {
		if strings.Contains(combined, kw) {
			return true
		}
	}
	return false
}

var prescriptionKeywords = []string{
	"vijaya extract",
	"vijaya leaf extract",
	"thc",
	"tetrahydrocannabinol",
	"rso",
	"rick simpson",
	"prescription",
	"doctor prescription",
	"high thc",
	"thc dominant",
	"thc-dominant",
	"dewaxed extract",
	"cannabis extract paste",
	"full extract cannabis oil",
}
