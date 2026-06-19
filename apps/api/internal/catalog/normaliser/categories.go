package normaliser

import (
	"regexp"
	"strings"
)

// ── Classification design ─────────────────────────────────────────────────────
//
// Three real-world failure modes drove this design (all observed in the live
// catalogue):
//
//  1. NEGATED MARKETING COPY — "No need to smoke or vape; take the capsule with
//     water" made a capsule vapeable. Negation windows are stripped before any
//     matching.
//  2. DESCRIPTION NOISE BEATING THE NAME — the product NAME states the form
//     ("Capsules 100mg", "Gummy Vati", "Oil - 30ml"); descriptions are marketing
//     copy that mentions every other form for contrast. So the name is
//     authoritative: description-derived forms are used ONLY when the name
//     yields nothing, and that fallback is flagged low-confidence.
//  3. PHYSICALLY IMPOSSIBLE COMBOS — "Bach Flower remedy" became smokable (bare
//     word "flower"), tinctures became smokable, gummies became vapeable. A
//     coherence matrix removes combinations that cannot coexist in one product.

// ClassifyWithConfidence classifies a product's consumption form(s).
// First element of cats is the primary category. ambiguous=true means a human
// should confirm the form (routed to the review queue by the caller).
func ClassifyWithConfidence(name, description, rawCategory string) (cats []string, ambiguous bool, reason string) {
	lowName := stripNegations(strings.ToLower(name))
	lowDesc := stripNegations(strings.ToLower(description + " " + rawCategory))
	lowAll := lowName + " " + lowDesc

	// ── Pet is EXCLUSIVE — and NAME-FIRST ─────────────────────────────────────
	// Animal products are never browsed alongside human forms. Three signals,
	// strongest first: the NAME; the source site's own category breadcrumb
	// ("CBD for Pets" — the seller's classification, trusted); and finally
	// FORMULATION-INTENT phrases in the (warning-stripped) description. Loose
	// mentions ("safe for pets", "keep away from children and pets") on human
	// products must never trigger this.
	if rePet.MatchString(lowName) ||
		rePet.MatchString(strings.ToLower(rawCategory)) ||
		reStrongPet.MatchString(rePetWarning.ReplaceAllString(lowDesc, " ")) {
		return []string{"pet"}, false, ""
	}
	// ── Apparel is EXCLUSIVE (hemp clothing from aggregators) ────────────────
	// NAME or breadcrumb only — descriptions mention "free tee with purchase"
	// style cross-sells that must not reclassify a wellness product.
	if reApparel.MatchString(lowName) || reApparel.MatchString(strings.ToLower(rawCategory)) {
		return []string{"apparel"}, false, ""
	}

	// ── Form detection: NAME first, description only as fallback ─────────────
	set := detectForms(lowName)
	fromDesc := false
	if len(set) == 0 {
		set = detectForms(lowDesc)
		fromDesc = len(set) > 0
	}

	// Pure concentrate ("not diluted with any carrier oil", dab, distillate) is
	// a vape/dab product even when the text never says "vape". This signal is
	// trusted from the description too — it's a physical property, not noise.
	if reConcentrate.MatchString(lowAll) && !set["edible_solid"] && !set["topical"] {
		set["vapeable"] = true
	}

	// ── Coherence matrix: remove physically impossible combinations ──────────
	// Topical FIRST: cosmetic names carry food-flavour words ("Lip Balm —
	// Chocolate", "Cocoa & Coffee") that would otherwise win as edible.
	// A balm/cream/spray is applied to skin — not eaten, drunk, or inhaled.
	if set["topical"] {
		delete(set, "edible_solid")
		delete(set, "edible")
		delete(set, "tincture")
		delete(set, "smokable")
		delete(set, "vapeable")
		delete(set, "beverage")
		delete(set, "extract")
	}
	// A solid oral form (capsule/gummy/tablet) is eaten, full stop.
	if set["edible_solid"] {
		delete(set, "vapeable")
		delete(set, "smokable")
		delete(set, "tincture")
		delete(set, "beverage")
		delete(set, "topical")
		delete(set, "extract") // a gummy is made WITH extract; its form is gummy
	}
	// A sublingual oil/tincture is not smoked.
	if set["tincture"] {
		delete(set, "smokable")
	}
	// An explicit vape product (name says vape/cart) is not a sublingual oil.
	if set["vapeable"] && reVapeable.MatchString(lowName) {
		delete(set, "tincture")
	}

	// Raw extract/RSO with no other form is most commonly ingested orally.
	autoEdible := set["extract"] && !set["edible"] && !set["edible_solid"] &&
		!set["vapeable"] && !set["tincture"] && !set["beverage"]

	// ── Nutrition: hemp food with no cannabinoid content ─────────────────────
	if len(set) == 0 && !reCannabinoid.MatchString(lowAll) && reNutrition.MatchString(lowAll) {
		set["nutrition"] = true
	}

	// ── Assemble in priority order (first = primary = the consumption form) ──
	for _, f := range formPriority {
		if set[f] {
			cats = append(cats, publicCat(f))
		}
	}
	cats = dedupStrings(cats)
	if autoEdible {
		cats = append(cats, "edible")
	}
	if len(cats) == 0 {
		return []string{"other"}, true, "could not determine product form"
	}
	if fromDesc {
		return cats, true, "form inferred from description only — name has no form signal"
	}
	return cats, false, ""
}

// ClassifyCategories is the legacy entrypoint (confidence discarded).
func ClassifyCategories(name, description, rawCategory string) []string {
	cats, _, _ := ClassifyWithConfidence(name, description, rawCategory)
	return cats
}

// PrimaryCategory returns the first (most specific) category.
func PrimaryCategory(cats []string) string {
	if len(cats) == 0 {
		return "other"
	}
	return cats[0]
}

// CategoryConfidence is kept for compatibility; ClassifyWithConfidence is the
// real signal now. Only the catch-all bucket is flagged here.
func CategoryConfidence(cats []string) (bool, string) {
	if len(cats) == 1 && cats[0] == "other" {
		return true, "could not determine product form"
	}
	return false, ""
}

// ── Internals ────────────────────────────────────────────────────────────────

// formPriority orders detected forms most-specific-first; the first present
// becomes the primary category. edible_solid and edible both map to "edible".
var formPriority = []string{
	"topical", "vapeable", "smokable", "edible_solid", "beverage", "edible",
	"tincture", "extract", "nutrition",
}

func publicCat(form string) string {
	if form == "edible_solid" {
		return "edible"
	}
	return form
}

func detectForms(s string) map[string]bool {
	set := map[string]bool{}
	for form, re := range formRules {
		if re.MatchString(s) {
			set[form] = true
		}
	}
	return set
}

var formRules = map[string]*regexp.Regexp{
	// Solid oral forms — the strongest, least ambiguous signal there is.
	"edible_solid": wordSet("gummy", "gummies", "capsule", "capsules", "softgel",
		"softgels", "soft gel", "tablet", "tablets", "pill", "pills", "vati",
		"chocolate", "brownie", "brownies", "cookie", "cookies", "candy",
		"candies", "chew", "chews", "lozenge", "lozenges", "modak", "ladoo",
		"laddu", "barfi", "murabba"),
	// Other edible signals (bhang is cultural-edible; honey infusions).
	"edible": wordSet("edible", "edibles", "bhang", "infused honey", "sweets"),
	// Skin application (incl. massage + skincare).
	"topical": wordSet("balm", "cream", "salve", "ointment", "lotion", "gel",
		"serum", "topical", "patch", "roll-on", "roll on", "rub", "spray",
		"lip balm", "body butter", "massage", "body oil", "muscle oil",
		"shampoo", "conditioner", "face wash", "moisturizer", "moisturiser",
		"face oil", "hair oil", "hair serum", "skin care", "skincare"),
	// Inhaled — combustion. STRONG signals only: bare "flower"/"bud" matched
	// Bach Flower remedies and botanical names. Flower counts only with a
	// cannabis qualifier.
	"smokable": wordSet("pre-roll", "preroll", "pre roll", "smoking blend",
		"smoking mix", "hashish", "charas", "dry herb", "cannabis flower",
		"hemp flower", "cbd flower", "infused flower", "hash"),
	// Inhaled — vapour.
	"vapeable": wordSet("vape", "vapes", "vaping", "vaporizer", "vaporiser",
		"cartridge", "cartridges", "vape pen", "vape kit", "disposable vape",
		"e-liquid", "eliquid", "e-juice", "ejuice", "vape juice", "vape liquid",
		"vape oil", "distillate", "shatter", "dab", "dabs", "dabbing"),
	// Sublingual / oral liquid.
	"tincture": wordSet("oil", "oils", "tincture", "tinctures", "drop", "drops",
		"sublingual", "oral drops", "oral spray"),
	// Drinks.
	"beverage": wordSet("tea", "coffee", "drink", "drinks", "beverage", "juice",
		"latte", "smoothie", "kombucha", "thandai", "drink mix"),
	// Raw concentrate / paste. A SYRINGE is an extract applicator (oral/dab
	// dosing of raw paste, often MCT-cut) — never smokable, never topical.
	"extract": wordSet("rso", "rick simpson", "feco", "extract", "extracts",
		"extract paste", "cannabis paste", "raw extract", "dewaxed", "resin",
		"hash oil", "full extract cannabis oil", "vijaya paste", "syringe"),
}

// reVapeable mirrors the vapeable rule for the "name explicitly says vape" check.
var reVapeable = formRules["vapeable"]

var (
	// rePet — applied to the NAME (a pet product says so in its name).
	rePet = wordSet("pet", "pets", "dog", "dogs", "doggo", "cat", "cats",
		"canine", "feline", "puppy", "puppies", "kitten", "kittens", "paw",
		"paws", "furry friend", "for pets", "for dogs", "for cats", "vet",
		"vet-approved", "veterinary")

	// reStrongPet — applied to the (warning-stripped) DESCRIPTION. Only
	// FORMULATION-INTENT phrases count: "formulated for dogs", "for your pet",
	// vet/species words. Loose "for pets" / "safe for pets" is household-safety
	// or cross-sell copy on human products and must not match.
	reStrongPet = regexp.MustCompile(`(?i)\b(?:(?:made|formulated|designed|crafted|created|specially)\s+(?:\w+\s+){0,3}?for\s+(?:pets|dogs|cats|animals)|for\s+your\s+(?:pet|dog|cat)|vet[\s-]?approved|veterinary|canine|feline|puppy|puppies|kitten|kittens)\b`)

	// rePetWarning — whole warning sentences mentioning pets/children, removed
	// from descriptions before the pet check.
	rePetWarning = regexp.MustCompile(`[^.!;]*(?:children\s+and\s+pets|pets\s+and\s+children|reach\s+of\s+(?:children|pets|animals)|away\s+from\s+(?:children|pets|animals)|(?:toxic|harmful|dangerous)\s+to\s+(?:pets|animals)|not\s+(?:for|suitable\s+for)\s+(?:pets|animals))[^.!;]*`)

	reApparel = wordSet("kurta", "kurtas", "t-shirt", "tshirt", "tee", "tees",
		"shirt", "jeans", "trouser", "trousers", "jacket", "hoodie",
		"sweatshirt", "scarf", "apparel", "clothing", "fabric", "garment")

	reNutrition = wordSet("protein", "hemp seed", "hemp seeds", "hemp heart",
		"hemp hearts", "hemp flour", "hemp bar", "omega", "granola",
		"trail mix", "hemp powder")

	reCannabinoid = wordSet("cbd", "thc", "vijaya", "cannabis extract",
		"cannabinoid", "cannabidiol", "full spectrum", "broad spectrum")

	// Concentrate signals meaning "made for vaping/dabbing" even with no vape
	// keyword: a pure cannabinoid extract NOT cut with a carrier oil. This is a
	// deliberate negation we KEEP (distinct from stripNegations).
	reConcentrate = regexp.MustCompile(`(?i)not\s+diluted\s+with|undiluted|without\s+(?:any\s+)?carrier\s*oil|no\s+carrier\s*oil|carrier[\s-]?oil[\s-]?free`)

	// Negated form mentions — "no need to smoke or vape", "without smoking",
	// "alternative to vaping", "smoke-free". Stripped before classification so
	// contrast-marketing can't tag the wrong form.
	reNegation = regexp.MustCompile(`(?i)\b(?:no need to|without|instead of|alternative to|not (?:for|meant for|intended for)|don'?t|do not|never|avoid)\b[\s\w]{0,20}?\b(?:smok|vap|inhal)\w*(?:\s*(?:,|or|and)\s*(?:smok|vap|inhal)\w*)*`)
	reFormFree = regexp.MustCompile(`(?i)\b(?:smoke|smoking|vape|vaping)[\s-]free\b`)
)

func stripNegations(s string) string {
	s = reNegation.ReplaceAllString(s, " ")
	return reFormFree.ReplaceAllString(s, " ")
}

// wordSet compiles a case-insensitive, word-boundary alternation. Phrases with
// spaces/hyphens are matched literally, anchored on \b at the outer edges.
func wordSet(words ...string) *regexp.Regexp {
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = regexp.QuoteMeta(w)
	}
	return regexp.MustCompile(`(?i)\b(?:` + strings.Join(quoted, "|") + `)\b`)
}

func dedupStrings(in []string) []string {
	seen := map[string]bool{}
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
