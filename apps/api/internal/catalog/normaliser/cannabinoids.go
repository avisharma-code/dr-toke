package normaliser

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// CannabinoidResult holds the extracted cannabinoid data from product text.
type CannabinoidResult struct {
	CBDMG               float64
	THCMG               float64
	TotalCannabinoidsMG float64
	ConcentrationType   string // 'cbd' | 'thc' | 'total' | 'hemp_seed' | 'unknown'
}

// BestMG returns the most relevant mg value for ₹/mg computation.
// CBD takes priority, then THC, then total.
func (r CannabinoidResult) BestMG() float64 {
	if r.CBDMG > 0 { return r.CBDMG }
	if r.THCMG > 0 { return r.THCMG }
	return r.TotalCannabinoidsMG
}

var (
	// "500mg CBD" or "CBD 500mg" or "CBD-500mg"
	reCBDExplicit = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*mg[\s-]*CBD|CBD[\s-]*(\d+(?:\.\d+)?)\s*mg`)
	// "500mg THC" or "THC 500mg"
	reTHCExplicit = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*mg[\s-]*THC|THC[\s-]*(\d+(?:\.\d+)?)\s*mg`)
	// "THC:CBD 1:2" with total mg anywhere nearby
	reRatioTHCCBD = regexp.MustCompile(`(?i)THC\s*:\s*CBD\s*(\d+(?:\.\d+)?)\s*:\s*(\d+(?:\.\d+)?)`)
	reRatioCBDTHC = regexp.MustCompile(`(?i)CBD\s*:\s*THC\s*(\d+(?:\.\d+)?)\s*:\s*(\d+(?:\.\d+)?)`)
	// "5% CBD" with volume "30ml"
	rePctCBD = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*%\s*CBD`)
	rePctTHC = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*%\s*THC`)
	// Volume in ml (for % calculation)
	reVolML = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*ml`)
	// Generic mg (fallback)
	reGenericMG = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*mg`)
	// Hemp seed keywords
	reHempSeed = regexp.MustCompile(`(?i)hemp\s*seed\s*oil|hemp\s*seed|hemp\s*heart|hemp\s*protein|hemp\s*flour`)
)

var reTHCFree = regexp.MustCompile(`(?i)thc[\s-]*free|0\s*%?\s*thc|zero\s*thc|no\s*thc|thc[\s-]*less`)

// ExtractCannabinoids parses cannabinoid content from product name + description.
func ExtractCannabinoids(name, description string) CannabinoidResult {
	combined := name + " " + description
	thcFree := reTHCFree.MatchString(combined)

	// 1. Explicit CBD mg — "500mg CBD" or "CBD 500mg"
	if m := reCBDExplicit.FindStringSubmatch(combined); m != nil {
		v := parseF(first(m[1], m[2]))
		if v > 0 {
			return CannabinoidResult{CBDMG: v, TotalCannabinoidsMG: v, ConcentrationType: "cbd"}
		}
	}

	// 2. Explicit THC mg — skip entirely if the product is labelled THC-free
	if !thcFree {
		if m := reTHCExplicit.FindStringSubmatch(combined); m != nil {
			v := parseF(first(m[1], m[2]))
			if v > 0 {
				return CannabinoidResult{THCMG: v, TotalCannabinoidsMG: v, ConcentrationType: "thc"}
			}
		}
	}

	// 3. THC:CBD ratio + total mg anywhere in text
	totalFromGeneric := extractGenericMG(combined)
	if m := reRatioTHCCBD.FindStringSubmatch(combined); m != nil {
		thcPart := parseF(m[1])
		cbdPart := parseF(m[2])
		if thcPart+cbdPart > 0 && totalFromGeneric > 0 {
			ratio := totalFromGeneric / (thcPart + cbdPart)
			return CannabinoidResult{
				THCMG:               round2(thcPart * ratio),
				CBDMG:               round2(cbdPart * ratio),
				TotalCannabinoidsMG: totalFromGeneric,
				ConcentrationType:   "total",
			}
		}
	}
	if m := reRatioCBDTHC.FindStringSubmatch(combined); m != nil {
		cbdPart := parseF(m[1])
		thcPart := parseF(m[2])
		if thcPart+cbdPart > 0 && totalFromGeneric > 0 {
			ratio := totalFromGeneric / (cbdPart + thcPart)
			return CannabinoidResult{
				CBDMG:               round2(cbdPart * ratio),
				THCMG:               round2(thcPart * ratio),
				TotalCannabinoidsMG: totalFromGeneric,
				ConcentrationType:   "total",
			}
		}
	}

	// 4. % CBD with volume → calculate mg
	//    e.g. "5% CBD 30ml" → 0.05 * 30 * 1000 * 0.9 ≈ 1350mg
	//    (density ~0.9 g/ml for hemp oil; we use 1.0 as conservative estimate)
	if m := rePctCBD.FindStringSubmatch(combined); m != nil {
		pct := parseF(m[1])
		vol := extractVolumeML(combined)
		if pct > 0 && vol > 0 {
			mgCBD := round2(pct / 100 * vol * 1000)
			return CannabinoidResult{CBDMG: mgCBD, TotalCannabinoidsMG: mgCBD, ConcentrationType: "cbd"}
		}
	}

	// 5. % THC with volume (skip if THC-free)
	if !thcFree {
		if m := rePctTHC.FindStringSubmatch(combined); m != nil {
			pct := parseF(m[1])
			vol := extractVolumeML(combined)
			if pct > 0 && vol > 0 {
				mgTHC := round2(pct / 100 * vol * 1000)
				return CannabinoidResult{THCMG: mgTHC, TotalCannabinoidsMG: mgTHC, ConcentrationType: "thc"}
			}
		}
	}

	// 6. Hemp seed oil / nutrition — no cannabinoids, ₹/mg meaningless
	low := strings.ToLower(combined)
	if reHempSeed.MatchString(combined) && !strings.Contains(low, "cbd") && !strings.Contains(low, "vijaya") {
		return CannabinoidResult{ConcentrationType: "hemp_seed"}
	}

	// 7. Generic mg fallback — we have a number but don't know exactly what it's of.
	// Only attribute it to a cannabinoid if the product clearly references one.
	if totalFromGeneric > 0 {
		switch {
		case strings.Contains(low, "cbd"):
			// CBD-labelled product with a generic mg → treat as CBD content
			return CannabinoidResult{CBDMG: totalFromGeneric, TotalCannabinoidsMG: totalFromGeneric, ConcentrationType: "cbd"}
		case strings.Contains(low, "vijaya") || strings.Contains(low, "cannabis") ||
			strings.Contains(low, "cannabinoid") || (!thcFree && strings.Contains(low, "thc")):
			return CannabinoidResult{TotalCannabinoidsMG: totalFromGeneric, ConcentrationType: "total"}
		default:
			// A number with no cannabinoid context (e.g. Ayurvedic herb tablets).
			// Don't claim it's cannabinoid mg — leave type unknown so ₹/mg stays null.
			return CannabinoidResult{ConcentrationType: "unknown"}
		}
	}

	return CannabinoidResult{ConcentrationType: "unknown"}
}

func extractGenericMG(s string) float64 {
	matches := reGenericMG.FindAllStringSubmatch(s, -1)
	best := 0.0
	for _, m := range matches {
		v := parseF(m[1])
		if v > best && v < 100000 { // sanity cap
			best = v
		}
	}
	return best
}

func extractVolumeML(s string) float64 {
	if m := reVolML.FindStringSubmatch(s); m != nil {
		return parseF(m[1])
	}
	return 0
}

func parseF(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

func first(a, b string) string {
	if a != "" { return a }
	return b
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
