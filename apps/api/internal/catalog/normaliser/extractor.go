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
	reMG = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*mg`)
	reML = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*ml`)
	// "5g", "5gm", "30 gms", "50 grams" — but NOT "5mg" (the (?:m)? must not
	// swallow the m of mg; negative ordering: mg is matched by reMG, and here
	// we require g/gm/gms/gram with a boundary, not preceded by m.
	reG     = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*(?:g|gm|gms|gram|grams)\b`)
	rePrice = regexp.MustCompile(`[\d,]+(?:\.\d+)?`)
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
	case isCannabinoidIsolate(s):
		return "isolate"
	default:
		return "unknown"
	}
}

// isCannabinoidIsolate distinguishes a CBD isolate from "pea/whey/soy PROTEIN
// isolate" ingredients in hemp food — bare contains("isolate") was filling the
// isolate filter with protein bars.
func isCannabinoidIsolate(s string) bool {
	if strings.Contains(s, "cbd isolate") || strings.Contains(s, "cannabidiol isolate") ||
		strings.Contains(s, "cbg isolate") || strings.Contains(s, "isolate tincture") {
		return true
	}
	if !strings.Contains(s, "isolate") {
		return false
	}
	// generic "isolate": needs cannabinoid context AND no protein context
	if strings.Contains(s, "protein isolate") || strings.Contains(s, "whey") ||
		strings.Contains(s, "pea protein") || strings.Contains(s, "soy protein") ||
		strings.Contains(s, "protein bar") || strings.Contains(s, "protein powder") {
		return false
	}
	return strings.Contains(s, "cbd") || strings.Contains(s, "cannabinoid") || strings.Contains(s, "cannabidiol")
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
