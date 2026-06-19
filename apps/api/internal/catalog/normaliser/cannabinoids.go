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

// BestMG returns the mg of the DOMINANT cannabinoid — i.e. the basis named by
// ConcentrationType — so ₹/mg and the product fingerprint key off the right
// number. (A 10:1 THC:CBD product must price per mg of THC, not its trace CBD.)
func (r CannabinoidResult) BestMG() float64 {
	switch r.ConcentrationType {
	case "cbd":
		return r.CBDMG
	case "thc":
		return r.THCMG
	case "total":
		return r.TotalCannabinoidsMG
	}
	if r.CBDMG > 0 {
		return r.CBDMG
	}
	if r.THCMG > 0 {
		return r.THCMG
	}
	return r.TotalCannabinoidsMG
}

var (
	// Label-first ("CBD 91mg") is matched in preference to number-first
	// ("91mg CBD"), because in lists like "THC 909mg CBD 91mg" each number
	// belongs to the cannabinoid it FOLLOWS — number-first would mis-assign the
	// preceding cannabinoid's value to the next label. Number-first tolerates
	// "of/the/pure" ("500mg of CBD"). All matches are scanned and the MAX taken:
	// per-serving figures ("2.1 mg of CBD per drop") are always smaller than the
	// pack-level figure in the same text.
	reCBDLabelFirst = regexp.MustCompile(`(?i)CBD[\s:_-]*(\d+(?:\.\d+)?)\s*mg`)
	reCBDNumFirst   = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*mg\s*(?:of\s+)?(?:the\s+)?(?:pure\s+)?[\s_-]*CBD`)
	reTHCLabelFirst = regexp.MustCompile(`(?i)THC[\s:_-]*(\d+(?:\.\d+)?)\s*mg`)
	reTHCNumFirst   = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*mg\s*(?:of\s+)?(?:the\s+)?(?:pure\s+)?[\s_-]*THC`)
	// "5% CBD" / "5% THC" with volume "30ml"
	rePctCBD = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*%\s*CBD`)
	rePctTHC = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*%\s*THC`)
	// Volume in ml (for % calculation)
	reVolML = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*ml`)
	// Generic mg (fallback)
	reGenericMG = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*mg`)
	// Hemp seed keywords. Bare "hemp oil" counts too — colloquially it can mean
	// CBD oil, but the name-first gate only applies this when the NAME has no
	// CBD/vijaya mention, and a "Hemp Oil" with no cannabinoid claim is seed oil.
	reHempSeed = regexp.MustCompile(`(?i)hemp\s*seed\s*oil|hemp\s*seed|hemp\s*heart|hemp\s*protein|hemp\s*flour|hemp\s*oil`)

	// Ratio in BOTH word orders:
	//   numbers-first:  "10:1 THC:CBD", "(10:1 THC:CBD)"
	//   label-first:    "THC:CBD 10:1", "THC:CBD ratio of 10:1"
	// Separator class tolerates "|", parens, commas, hyphens between the ratio
	// and its label — real listings write "(1:1|THC:CBD)".
	reRatioNumFirst   = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*:\s*(\d+(?:\.\d+)?)[\s|()/,-]*(?:ratio\s*)?(thc\s*:\s*cbd|cbd\s*:\s*thc)`)
	reRatioLabelFirst = regexp.MustCompile(`(?i)(thc\s*:\s*cbd|cbd\s*:\s*thc)[\s|()/,-]*(?:ratio\s*)?(?:of\s*)?(\d+(?:\.\d+)?)\s*:\s*(\d+(?:\.\d+)?)`)

	// THC-dominant wording — disambiguates an otherwise-generic mg.
	reTHCDominant = regexp.MustCompile(`(?i)thc[\s-]*dominant|dominant\s*thc|high[\s-]*thc|thc[\s-]*rich|thc[\s-]*tolerance|thc[\s-]*heavy`)

	// Bare ratio with no THC:CBD label — "(10:1)", "1:3". An UNEQUAL bare ratio
	// is only trusted when the dominant cannabinoid is determinable elsewhere;
	// an EQUAL one (1:1) needs no orientation at all.
	reRatioBare = regexp.MustCompile(`(\d{1,2}(?:\.\d+)?)\s*:\s*(\d{1,2}(?:\.\d+)?)`)

	// Full chemical names — normalised to the abbreviations all the adjacency
	// patterns expect ("2000 mg Tetrahydrocannabinol - THC" was invisible).
	reCannabidiol          = regexp.MustCompile(`(?i)cannabidiol`)
	reTetrahydrocannabinol = regexp.MustCompile(`(?i)tetrahydrocannabinol`)
)

// NOTE the \b before 0: without it, "5(0% THC)" inside "50% THC" / "...00 THC"
// inside "4000 THC" matched, marking half the balanced catalogue THC-free.
var reTHCFree = regexp.MustCompile(`(?i)thc[\s-]*free|\b0(?:\.0+)?\s*%?\s*thc\b|zero\s*thc|\bno\s+thc\b|thc[\s-]*less`)

// reTraceTHC — legal-compliance trace mentions ("<0.3% THC", "trace amounts of
// THC", "non-psychoactive"). For ATTRIBUTION these mean THC is not a dosed
// cannabinoid: a "CBD Oil 2000mg ... contains <0.3% THC" is 2000mg of CBD, not
// 2000mg of mystery "total cannabinoids".
var reTraceTHC = regexp.MustCompile(`(?i)(?:less\s+than|under|below|<)\s*0?\.3\s*%|trace(?:s|\s+amounts?)?\s+of\s+thc|thc\s+in\s+trace|non[\s-]?psychoactive`)

// reCannabinoidPair — "CBD + THC", "THC/CBD": a number next to the PAIR is the
// combined content, not either cannabinoid's. Scrubbed before per-cannabinoid
// extraction so "CBD + THC - 1500mg" can't attribute 1500mg to one of them.
// (":" is deliberately not in the separator class — "THC:CBD 10:1" is a ratio.)
var reCannabinoidPair = regexp.MustCompile(`(?i)\b(?:cbd\s*[+&/]\s*thc|thc\s*[+&/]\s*cbd)\b`)

// ExtractCannabinoids parses cannabinoid content from product name + description.
// It captures CBD and THC independently (not first-match-wins), understands
// THC:CBD ratios written in either order, and falls back to a single generic mg
// only when the cannabinoid is otherwise determinable from context.
func ExtractCannabinoids(name, description string) CannabinoidResult {
	combined := name + " " + description
	// Normalise chemical names to abbreviations so adjacency patterns see them.
	combined = reCannabidiol.ReplaceAllString(combined, "CBD")
	combined = reTetrahydrocannabinol.ReplaceAllString(combined, "THC")
	low := strings.ToLower(combined)
	thcFree := reTHCFree.MatchString(combined)

	// NAME-FIRST hemp seed: a product NAMED "Hemp Seed Oil" is seed oil — full
	// stop — even when its description name-drops CBD ("unlike CBD oil, ...")
	// or lists tiny comparison figures that explicit extraction would grab.
	lowNameEarly := strings.ToLower(name)
	if reHempSeed.MatchString(name) && !strings.Contains(lowNameEarly, "cbd") && !strings.Contains(lowNameEarly, "vijaya") {
		return CannabinoidResult{ConcentrationType: "hemp_seed"}
	}

	// A number adjacent to the "CBD + THC" PAIR is combined content — scrub the
	// pair so per-cannabinoid extraction can't claim it for one side. Identity
	// and ratio matching still use the original text.
	scrubbed := reCannabinoidPair.ReplaceAllString(combined, " cannabinoid-blend ")

	var cbd, thc float64

	// 1. Explicit per-cannabinoid mg — capture BOTH if present (label-first wins).
	cbd = explicitMG(reCBDLabelFirst, reCBDNumFirst, scrubbed)
	if !thcFree {
		thc = explicitMG(reTHCLabelFirst, reTHCNumFirst, scrubbed)
	}

	// 2. % with volume OR weight → mg, filling whichever is still missing.
	// Isolates are sold by GRAMS ("100% CBD - 5gm" = 5000mg), so a weight base
	// works when no ml volume exists (1 g ≈ 1000 mg).
	base := extractVolumeML(combined)
	if base == 0 {
		base = ExtractWeightG(combined)
	}
	if cbd == 0 && base > 0 {
		if m := rePctCBD.FindStringSubmatch(scrubbed); m != nil {
			cbd = round2(parseF(m[1]) / 100 * base * 1000)
		}
	}
	if thc == 0 && !thcFree && base > 0 {
		if m := rePctTHC.FindStringSubmatch(scrubbed); m != nil {
			// ≤0.3% THC is the hemp legal limit — a compliance disclaimer
			// ("less than 0.3% THC"), not a dosed cannabinoid.
			if pct := parseF(m[1]); pct > 0.3 {
				thc = round2(pct / 100 * base * 1000)
			}
		}
	}

	// The headline total is NAME-FIRST: descriptions carry raw-herb weights
	// ("10000 mg of Strong Vijaya Extract") and pack-variant figures that are
	// NOT this product's cannabinoid content.
	nameNorm := reTetrahydrocannabinol.ReplaceAllString(reCannabidiol.ReplaceAllString(name, "CBD"), "THC")
	total := extractGenericMG(nameNorm)
	if total == 0 {
		total = extractGenericMG(combined)
	}

	if cbd > 0 || thc > 0 {
		// Per-serving reconciliation: explicit figures like "2.1 mg of CBD per
		// drop" are far below the pack total in the name — scale them up to the
		// name total, preserving their ratio ("1000mg, 2.1+2.1 per drop" →
		// 500/500).
		if total > 0 && (cbd+thc)*5 <= total {
			f := total / (cbd + thc)
			cbd, thc = round2(cbd*f), round2(thc*f)
		}
		return finalize(cbd, thc, thcFree)
	}

	// 3. Labelled ratio + a single total mg → split the total by the ratio.
	// A labelled THC:CBD ratio is the product's own dosing claim — more specific
	// than any generic "THC free" boilerplate, so it is NOT zeroed by thcFree.
	if total > 0 {
		if thcParts, cbdParts, ok := extractRatio(combined); ok {
			sum := thcParts + cbdParts
			if sum > 0 {
				thc = round2(thcParts / sum * total)
				cbd = round2(cbdParts / sum * total)
				return finalize(cbd, thc, false)
			}
		}
	}

	// Identity is determined NAME-FIRST (the same principle as category
	// classification): "CBD Oil 2000mg" whose description happens to mention THC
	// is a CBD product, not "total cannabinoids". Trace-THC disclaimers don't
	// count as THC being dosed.
	lowName := strings.ToLower(name)
	thcTrace := reTraceTHC.MatchString(combined)
	thcDominant := reTHCDominant.MatchString(combined) && !thcFree
	cbdNamed := strings.Contains(lowName, "cbd")
	thcNamed := strings.Contains(lowName, "thc") && !thcFree && !reTHCFree.MatchString(lowName)

	dominant := "" // which cannabinoid the headline mg belongs to
	switch {
	case thcDominant:
		dominant = "thc"
	case cbdNamed && !thcNamed:
		dominant = "cbd"
	case thcNamed && !cbdNamed:
		dominant = "thc"
	case strings.Contains(low, "cbd") && (thcFree || thcTrace || !strings.Contains(low, "thc")):
		dominant = "cbd"
	case strings.Contains(low, "thc") && !strings.Contains(low, "cbd") && !thcFree:
		dominant = "thc"
	}

	// 3b. Bare ratio ("(10:1)", "1:3", "1:1"). An EQUAL ratio needs no
	// orientation — split 50/50 whenever both cannabinoids are in play (this is
	// the "4000mg 1:1 listed as CBD-only" fix). An unequal one needs a
	// determinable dominant for the larger share.
	if total > 0 && !thcFree {
		if m := reRatioBare.FindStringSubmatch(combined); m != nil {
			a, b := parseF(m[1]), parseF(m[2])
			bothInPlay := strings.Contains(low, "cbd") && strings.Contains(low, "thc") && !thcTrace
			switch {
			case a > 0 && a == b && bothInPlay:
				return finalize(total/2, total/2, false)
			case a > 0 && b > 0 && a != b && dominant != "":
				hi, lo := a, b
				if b > a {
					hi, lo = b, a
				}
				major := round2(hi / (hi + lo) * total)
				minor := round2(lo / (hi + lo) * total)
				if dominant == "cbd" {
					return finalize(major, minor, thcFree)
				}
				return finalize(minor, major, thcFree)
			}
		}
	}

	// 4. Hemp seed / nutrition — no cannabinoids, ₹/mg meaningless.
	if reHempSeed.MatchString(combined) && !strings.Contains(low, "cbd") && !strings.Contains(low, "vijaya") {
		return CannabinoidResult{ConcentrationType: "hemp_seed"}
	}

	// 5. Generic mg, attributed by the identity resolved above.
	if total > 0 {
		// Explicit CBD+THC pair with NO stated split: assume the market-standard
		// balanced 1:1. This is the neutral (maximum-entropy) estimate — Indian
		// "CBD + THC" full-spectrum products without a printed ratio are sold as
		// balanced — and it gives both ₹/mg figures with bounded error instead
		// of an unusable "total" bucket. Guard: if an UNORIENTED ratio is
		// present ("THC+CBD (2:1)" — lopsided but direction unknown), 1:1 would
		// contradict the label, so those stay honest-total.
		bothMentioned := strings.Contains(low, "cbd") && strings.Contains(low, "thc") &&
			!thcFree && !thcTrace
		if dominant == "" && bothMentioned && !reRatioBare.MatchString(combined) {
			return finalize(total/2, total/2, thcFree)
		}
		switch {
		case dominant == "cbd":
			return CannabinoidResult{CBDMG: total, TotalCannabinoidsMG: total, ConcentrationType: "cbd"}
		case dominant == "thc":
			return CannabinoidResult{THCMG: total, TotalCannabinoidsMG: total, ConcentrationType: "thc"}
		case strings.Contains(low, "vijaya") || strings.Contains(low, "cannabis") ||
			strings.Contains(low, "cannabinoid") ||
			(strings.Contains(low, "cbd") && strings.Contains(low, "thc")):
			// Genuinely mixed with unknown split — the only honest "total".
			return CannabinoidResult{TotalCannabinoidsMG: total, ConcentrationType: "total"}
		default:
			// A number with no cannabinoid context (e.g. Ayurvedic herb tablets).
			return CannabinoidResult{ConcentrationType: "unknown"}
		}
	}

	return CannabinoidResult{ConcentrationType: "unknown"}
}

// finalize sets the dominant basis from the CBD/THC split. A cannabinoid that is
// ≥3× the other makes the product "cbd"- or "thc"-dominant; otherwise "total".
func finalize(cbd, thc float64, thcFree bool) CannabinoidResult {
	if thcFree {
		thc = 0
	}
	r := CannabinoidResult{
		CBDMG:               round2(cbd),
		THCMG:               round2(thc),
		TotalCannabinoidsMG: round2(cbd + thc),
	}
	switch {
	case cbd > 0 && thc > 0:
		hi, lo := cbd, thc
		if thc > cbd {
			hi, lo = thc, cbd
		}
		switch {
		case lo > 0 && hi/lo >= 3 && thc > cbd:
			r.ConcentrationType = "thc"
		case lo > 0 && hi/lo >= 3:
			r.ConcentrationType = "cbd"
		default:
			r.ConcentrationType = "total"
		}
	case cbd > 0:
		r.ConcentrationType = "cbd"
	case thc > 0:
		r.ConcentrationType = "thc"
	default:
		r.ConcentrationType = "unknown"
	}
	return r
}

// extractRatio returns (thcParts, cbdParts, ok) for a THC:CBD ratio written in
// either order.
func extractRatio(s string) (float64, float64, bool) {
	if m := reRatioNumFirst.FindStringSubmatch(s); m != nil {
		return orientRatio(m[3], parseF(m[1]), parseF(m[2]))
	}
	if m := reRatioLabelFirst.FindStringSubmatch(s); m != nil {
		return orientRatio(m[1], parseF(m[2]), parseF(m[3]))
	}
	return 0, 0, false
}

// orientRatio maps "a:b" against the label to (thcParts, cbdParts).
func orientRatio(label string, a, b float64) (float64, float64, bool) {
	if a <= 0 && b <= 0 {
		return 0, 0, false
	}
	if strings.HasPrefix(strings.ToLower(strings.ReplaceAll(label, " ", "")), "thc") {
		return a, b, true // thc:cbd = a:b
	}
	return b, a, true // cbd:thc = a:b → thc=b, cbd=a
}

// RatioConflict reports whether the extraction result contradicts the text: a
// ratio is printed and both cannabinoids are in play, yet extraction resolved
// to a single cannabinoid. These should be human-reviewed, not shipped wrong.
func RatioConflict(r CannabinoidResult, name, description string) bool {
	single := (r.ConcentrationType == "cbd" && r.THCMG == 0) ||
		(r.ConcentrationType == "thc" && r.CBDMG == 0)
	if !single {
		return false
	}
	combined := name + " " + description
	low := strings.ToLower(combined)
	if !strings.Contains(low, "cbd") || !strings.Contains(low, "thc") {
		return false
	}
	if reTHCFree.MatchString(combined) || reTraceTHC.MatchString(combined) {
		return false // "0% THC" / trace products legitimately resolve single
	}
	return reRatioBare.MatchString(combined)
}

// explicitMG returns the mg for one cannabinoid, preferring the label-first
// form over number-first, and the LARGEST match within each form — texts list
// both per-serving and pack-level figures ("2.1 mg of CBD per drop ... 500mg of
// CBD per bottle"); the pack-level figure is the larger one.
func explicitMG(labelFirst, numFirst *regexp.Regexp, s string) float64 {
	if v := maxSubmatch(labelFirst, s); v > 0 {
		return v
	}
	return maxSubmatch(numFirst, s)
}

func maxSubmatch(re *regexp.Regexp, s string) float64 {
	best := 0.0
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		if v := parseF(m[1]); v > best && v < 100000 {
			best = v
		}
	}
	return best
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
	if a != "" {
		return a
	}
	return b
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
