package normaliser

import "testing"

func TestRealFailures(t *testing.T) {
	cases := []struct {
		label, name, desc string
		wantPrimary       string
		forbid            []string
	}{
		{"capsule w/ negated vape copy",
			"CannaMed Cannabis Capsules 100mg (10 Capsules)",
			"Convenient and Discreet - No need to smoke or vape; take the capsule with water for an easy experience",
			"edible", []string{"vapeable", "smokable", "tincture"}},
		{"bach flower remedy",
			"Vior Naturals - Cherry Plum | Bach Flower Stock Concentrate - 10ml",
			"Fear of the mind being over-strained, of reason giving way. Bach Flower Cherry Plum",
			"other", []string{"smokable"}},
		{"dog mantra (pet exclusive)",
			"Calmosis Dog Mantra | India's Premium Vet-Approved THC-Free Tincture",
			"calming drops for dogs", "pet", []string{"smokable", "tincture", "vapeable"}},
		{"cannex concentrate",
			"Cannavedic - CannEx Strong Plus THC+CBD Extract (10:1 THC:CBD) 1000mg | 1ml",
			"pure cannabinoids and Terpenes and is not diluted with any carrier oil for a smooth experience",
			"vapeable", []string{"tincture", "smokable"}},
		{"sublingual oil",
			"Cannazo Calm Drops - CBD Dominant - Morning Bliss 30ml", "sublingual oil for anxiety",
			"tincture", []string{"smokable", "vapeable"}},
		{"gummy",
			"Indie Extracts - Full Spectrum Cannabis Gummies | 40mg", "tasty gummies made from premium extract, can be smoked... not really",
			"edible", []string{"vapeable", "smokable", "extract", "tincture"}},
		{"smoking blend",
			"Elinor Organics | Seafarer | Herbal Smoking Blend", "smoke or vaporize this herbal blend with tea-like flavours and chocolate notes",
			"smokable", []string{"edible", "beverage", "tincture"}},
		{"rso paste",
			"Hebe Shakti - Full-Spectrum RSO", "rick simpson oil paste for support",
			"extract", []string{"smokable", "vapeable"}},
		{"balm",
			"Indie Extracts - Recovery Balm | Peppermint - 50G", "cannabis infused balm. rub on sore muscles. made with cannabis extract from hemp flower",
			"topical", []string{"smokable", "edible", "tincture", "extract"}},
		{"bhang thandai",
			"Bhang Thandai Mix 100g", "traditional festival drink mix",
			"beverage", []string{"smokable"}},
		{"hemp protein",
			"Hemp Protein Powder 500g", "plant protein, omega rich",
			"nutrition", []string{"edible", "tincture"}},
		{"human product with pets-warning must NOT be pet",
			"Cannazo Vijaya Amrit Rich Oil 3325mg 15ml",
			"Premium full spectrum oil. Store in a cool, dry location. Keep out of reach of children and pets. Safety sealed.",
			"tincture", []string{"pet"}},
		{"pet product via strong description phrase",
			"Calmosis Calming Drops 200mg",
			"Specially formulated calming drops for your dog, vet approved and safe for daily use.",
			"pet", []string{"tincture"}},
		{"loose 'safe for pets' cross-sell copy must NOT be pet",
			"Cannazo Vijaya Amrit Rich Oil 3325mg 15ml",
			"Premium full-spectrum herbal wellness oil. Gentle formulation, also safe for pets and the whole family.",
			"tincture", []string{"pet"}},
		{"flavoured lip balm is topical, not edible",
			"Indus Hemp: Lip Balm - Chocolate 5G",
			"Nourishing chocolate flavoured lip balm with hemp oil.",
			"topical", []string{"edible"}},
		{"apparel cross-sell in desc must not reclassify",
			"Awshad Muscle Recovery Gel 50g",
			"Cooling gel for sore muscles. Order now and get a free tee with every purchase!",
			"topical", []string{"apparel"}},
		{"MCT-oil syringe is an extract — never smokable or topical",
			"Cannaronil Syringe 5000mg Balanced RAW",
			"Raw extract in MCT oil. Rub a drop... can be smoked by enthusiasts.",
			"extract", []string{"smokable", "topical"}},
	}
	for _, c := range cases {
		cats, amb, reason := ClassifyWithConfidence(c.name, c.desc, "")
		t.Logf("%-32s => %v (ambiguous=%v %s)", c.label, cats, amb, reason)
		if PrimaryCategory(cats) != c.wantPrimary {
			t.Errorf("%s: primary = %s, want %s", c.label, PrimaryCategory(cats), c.wantPrimary)
		}
		for _, f := range c.forbid {
			for _, got := range cats {
				if got == f {
					t.Errorf("%s: must NOT contain %q (got %v)", c.label, f, cats)
				}
			}
		}
	}

	// Source breadcrumb ("CBD for Pets") is a trusted pet signal even when the
	// name and description never say so.
	cats, _, _ := ClassifyWithConfidence("Cannapaw Wellness Oil 200mg", "gentle daily oil", "CBD for Pets")
	if PrimaryCategory(cats) != "pet" {
		t.Errorf("breadcrumb pet: primary = %s, want pet", PrimaryCategory(cats))
	}
}
