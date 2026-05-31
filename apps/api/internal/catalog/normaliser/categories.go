package normaliser

import "strings"

// ClassifyCategories returns ALL applicable categories for a product.
// First element is the primary category.
// A product can belong to multiple — RSO paste is extract + edible + (can be smoked).
func ClassifyCategories(name, description, rawCategory string) []string {
	low := strings.ToLower(name + " " + description + " " + rawCategory)
	seen := map[string]bool{}
	var cats []string

	add := func(c string) {
		if !seen[c] { seen[c] = true; cats = append(cats, c) }
	}

	// ── Pet is EXCLUSIVE ──────────────────────────────────────────────────────
	// A pet product is never browsed alongside human tinctures/edibles/topicals.
	// If it's for animals, that's its only top-level category.
	if matchAny(low, "pet", " dog", "dogs", " cat ", "cats", "canine", "feline",
		"for pets", "paw", "puppy", "kitten", "furry friend") {
		return []string{"pet"}
	}

	// ── Apparel / fashion is EXCLUSIVE too (hemp clothing from aggregators) ───
	if matchAny(low, "kurta", "t-shirt", "tshirt", "shirt", "jeans", "trouser",
		"jacket", "scarf", "bag", "wallet", "apparel", "clothing", "fabric") {
		return []string{"apparel"}
	}

	// ── Extract / RSO / Raw paste ─────────────────────────────────────────────
	// These are multi-use: can be eaten, vaporized, occasionally smoked.
	if matchAny(low,
		"rso", "rick simpson", "extract paste", "cannabis extract paste",
		"full extract cannabis oil", "feco", "dewaxed extract", "vijaya paste",
		"raw extract", "cannabis paste", "resin", "hash oil",
	) {
		add("extract")
		add("edible")   // RSO is most commonly ingested orally
	}

	// ── Smokable (flower, pre-roll, hash) ─────────────────────────────────────
	if matchAny(low, "flower", "bud", "pre-roll", "pre roll", "joint", "spliff",
		"hash", "hashish", "charas", "dry herb") {
		add("smokable")
	}

	// ── Vapeable ─────────────────────────────────────────────────────────────
	if matchAny(low, "vape", "vaping", "cartridge", "cart", "vape pen", "distillate cart") {
		add("vapeable")
	}

	// ── Edible (food/drink forms) ─────────────────────────────────────────────
	if matchAny(low,
		"gummy", "gummies", "chocolate", "brownie", "candy", "sweet",
		"bhang", "thandai", "modak", "ladoo", "barfi", "murabba",
		"chew", "lozenge", "edible",
	) {
		add("edible")
	}

	// ── Capsule / tablet ──────────────────────────────────────────────────────
	if matchAny(low, "capsule", "softgel", "tablet", "pill", "softcap", "cap") {
		add("edible")
	}

	// ── Tincture / Sublingual oil ─────────────────────────────────────────────
	// Massage oil and topical oil should NOT be classified as tincture.
	isMassage := matchAny(low, "massage", "body oil", "muscle oil")
	isTopical := matchAny(low, "balm", "cream", "salve", "ointment", "lotion", "gel",
		"serum", "topical", "patch", "roll-on", "rub", "relief oil")
	if !isMassage && !isTopical {
		if matchAny(low, "oil", "tincture", "drop", "sublingual", "oral") {
			add("tincture")
		}
	}

	// ── Topical ───────────────────────────────────────────────────────────────
	if isTopical || isMassage {
		add("topical")
	}
	if matchAny(low, "shampoo", "conditioner", "face wash", "moisturizer",
		"face oil", "skin care", "skincare", "hair oil", "hair serum") {
		add("topical")
	}

	// ── Beverage ─────────────────────────────────────────────────────────────
	if matchAny(low, "tea", "coffee", "drink", "beverage", "juice", "shot", "thandai mix") {
		add("beverage")
	}

	// ── Nutrition (hemp food with no significant cannabinoid content) ─────────
	// Only classify as nutrition if CBD/THC/Vijaya isn't prominently mentioned.
	hasCannabinoid := matchAny(low, "cbd", "thc", "vijaya", "cannabis extract", "cannabinoid")
	if !hasCannabinoid {
		if matchAny(low, "protein", "seed", "hemp heart", "hemp flour",
			"hemp bar", "hemp protein", "omega", "hemp seed") {
			add("nutrition")
		}
	}

	if len(cats) == 0 {
		add("other")
	}
	return cats
}

// PrimaryCategory returns the first (most specific) category.
func PrimaryCategory(cats []string) string {
	if len(cats) == 0 { return "other" }
	return cats[0]
}

func matchAny(s string, keywords ...string) bool {
	for _, kw := range keywords {
		if strings.Contains(s, kw) { return true }
	}
	return false
}
