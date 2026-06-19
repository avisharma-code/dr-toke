package normaliser

import "testing"

func TestCannabinoidAttribution(t *testing.T) {
	cases := []struct {
		label, name, desc string
		wantType          string
		wantCBD, wantTHC  float64 // 0 = don't care beyond type
	}{
		{
			"explicit both, label-first (CannEx)",
			"Cannavedic - CannEx Strong Plus THC+CBD Extract (10:1 THC:CBD) 1000mg | 1ml",
			"THC-dominant formulation. Cannabinoids THC 909mg CBD 91mg. THC:CBD ratio of 10:1.",
			"thc", 91, 909,
		},
		{
			"CBD product with trace-THC disclaimer must stay CBD",
			"StarCBD - CBD Oil Pain Relief - 750mg/30ml",
			"Pure CBD goodness. Contains less than 0.3% THC as permitted by law.",
			"cbd", 750, 0,
		},
		{
			"CBD in NAME, plain THC mention in desc — name wins",
			"Hempire CBD Tincture 2000mg",
			"Full spectrum extract with CBD, THC and minor cannabinoids working together.",
			"cbd", 2000, 0,
		},
		{
			"bare ratio + CBD-named → split, major share to CBD",
			"Monk's Hemp - Breath (10:1) Pain Relief CBD Oil - 3000mg 30ml",
			"Peppermint flavoured relief oil.",
			"cbd", 2727.27, 272.73,
		},
		{
			"CBD+THC pair, no ratio → assume balanced 1:1, both ₹/mg computable",
			"Cannarma Full Spectrum Cannabis Extract Oil CBD + THC - 1500mg 10ml",
			"Balanced full plant extract.",
			"total", 750, 750,
		},
		{
			"unoriented ratio — 1:1 would contradict label → honest total",
			"Mystery THC+CBD Oil (2:1) - 900mg 10ml",
			"Lopsided blend, direction unstated.",
			"total", 0, 0,
		},
		{
			"THC-free isolate",
			"Pure Isolate CBD Oil 1000mg - THC Free",
			"Zero THC, lab tested.",
			"cbd", 1000, 0,
		},
		{
			"hemp seed — no cannabinoids",
			"Cold Pressed Hemp Seed Oil 100ml",
			"Nutritious culinary oil, omega rich.",
			"hemp_seed", 0, 0,
		},
		{
			"full chemical names (IPV4000 ground truth: 2000/2000)",
			"Vijaya Extract - CBD THC Balanced -IPV4000 mg | 1:1 CBD:THC | Premium Dewaxed",
			"4000 mg of Cannabinoids 2000 mg Cannabidiol - CBD 2000 mg Tetrahydrocannabinol - THC",
			"total", 2000, 2000,
		},
		{
			"'50% THC' must NOT read as '0% THC' = thc-free (IPV4000 full text)",
			"Vijaya Extract - CBD THC Balanced -IPV4000 mg | 1:1 CBD:THC | Premium Dewaxed - 2000 mg - 5 ml",
			"Composition: Vijaya Extract 10000 mg of Strong Vijaya Extract 4000 mg of Cannabinoids 2000 mg Cannabidiol - CBD 2000 mg Tetrahydrocannabinol - THC Schedule E Drug 1:1 CBD:THC = 50% CBD : 50% THC Pure Extract - No carrier oil",
			"total", 2000, 2000,
		},
		{
			"genuine zero-THC phrasing still detected",
			"Pure CBD Isolate Drops 500mg - 0% THC",
			"Contains 0% THC. Pure isolate.",
			"cbd", 500, 0,
		},
		{
			"name total beats raw-herb weight in description",
			"Qurist De-Stress Gummies - 450mg CBD",
			"Made from 1800mg of premium hemp flower input material per batch.",
			"cbd", 450, 0,
		},
		{
			"per-drop figures scale to the name's pack total",
			"Cannaben Balance Oil - 1000 mg - 30ml",
			"Each drop delivers 2.1 mg of CBD and 2.1 mg of THC for balanced relief.",
			"total", 500, 500,
		},
		{
			"NAMED hemp seed oil stays seed oil despite CBD mention in desc",
			"Cannazo Hemp Seed Oil: Multipurpose Oil 100ml",
			"Unlike CBD oil, this multipurpose hemp seed oil is for skin and hair. 1 mg",
			"hemp_seed", 0, 0,
		},
		{
			"balanced 1:1 bare ratio splits (Cannabryl: 4000mg ground truth 1:1)",
			"Cannabryl - 4000 mg - 1:1 - Premium",
			"The 1:1 ratio of CBD and THC is all set to deliver amazing health effects.",
			"total", 2000, 2000,
		},
		{
			"labelled ratio with | separator",
			"Cannavedic CannaBalance THC+CBD Oil (1:1|THC:CBD) 1000mg, 10ml",
			"Balanced formulation.",
			"total", 500, 500,
		},
		{
			"'Nmg of CBD' wording + per-drop distractors (Cannabryl ground truth 500/500)",
			"Cannabryl - 1000 mg - 1:1 - Premium",
			"Each 30 ml bottle delivers you 1000 mg of the cannabidiol. The 1:1 ratio of CBD and THC. With each drop, you will get 2.1 mg of CBD and 2.1 mg of THC. 1000 mg of Cannabinoids per 30 ml bottle 500mg of CBD 500mg of THC Ratio of CBD : THC is 1:1 or 50/50",
			"total", 500, 500,
		},
	}
	for _, c := range cases {
		r := ExtractCannabinoids(c.name, c.desc)
		t.Logf("%-48s => cbd=%.2f thc=%.2f total=%.2f type=%s",
			c.label, r.CBDMG, r.THCMG, r.TotalCannabinoidsMG, r.ConcentrationType)
		if r.ConcentrationType != c.wantType {
			t.Errorf("%s: type = %s, want %s", c.label, r.ConcentrationType, c.wantType)
		}
		if c.wantCBD > 0 && !approx(r.CBDMG, c.wantCBD) {
			t.Errorf("%s: cbd = %.2f, want %.2f", c.label, r.CBDMG, c.wantCBD)
		}
		if c.wantTHC > 0 && !approx(r.THCMG, c.wantTHC) {
			t.Errorf("%s: thc = %.2f, want %.2f", c.label, r.THCMG, c.wantTHC)
		}
	}
}

func approx(got, want float64) bool {
	d := got - want
	return d > -0.5 && d < 0.5
}

func TestIsolateAndWeightBased(t *testing.T) {
	// Junaid #4b: gram-weight isolate — "100% CBD - 5gm" must yield 5000mg CBD.
	r := ExtractCannabinoids("Cannavedic - Pure CBD Isolate – 100% CBD 0%THC - 5gm", "Pure crystalline isolate.")
	if r.ConcentrationType != "cbd" || r.CBDMG < 4999 || r.CBDMG > 5001 {
		t.Errorf("gram isolate: got cbd=%.0f type=%s, want 5000/cbd", r.CBDMG, r.ConcentrationType)
	}
	// Junaid #4a: protein isolate is NOT a cannabinoid isolate.
	if ClassifyExtractType("hampa hemp protein bar with pea protein isolate, hemp hearts") == "isolate" {
		t.Error("protein isolate misclassified as cannabinoid isolate")
	}
	if ClassifyExtractType("cannavedic pure cbd isolate 99% cannabidiol") != "isolate" {
		t.Error("genuine cbd isolate not classified")
	}
}
