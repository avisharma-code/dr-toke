package dedup

import (
	"crypto/sha256"
	"fmt"
	"math"
	"strings"
)

// Fingerprint creates a deterministic identifier for a product.
// Same brand + normalised name + volume + concentration → same fingerprint.
func Fingerprint(brandSlug, normName string, volumeML, concentrationMG float64) string {
	key := fmt.Sprintf("%s|%s|%.1f|%.1f",
		brandSlug,
		strings.ToLower(strings.TrimSpace(normName)),
		volumeML,
		concentrationMG,
	)
	h := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%x", h[:16])
}

// JaroWinkler returns a similarity score between 0 and 1.
// Used for fuzzy product name matching.
func JaroWinkler(s1, s2 string) float64 {
	s1 = strings.ToLower(s1)
	s2 = strings.ToLower(s2)
	if s1 == s2 {
		return 1.0
	}

	jaro := jaroSimilarity(s1, s2)

	// Winkler prefix bonus (up to 4 chars)
	prefix := 0
	prefixMax := min(min(len(s1), len(s2)), 4)
	for i := 0; i < prefixMax; i++ {
		if s1[i] == s2[i] {
			prefix++
		} else {
			break
		}
	}

	return jaro + float64(prefix)*0.1*(1-jaro)
}

func jaroSimilarity(s1, s2 string) float64 {
	l1, l2 := len(s1), len(s2)
	if l1 == 0 && l2 == 0 {
		return 1.0
	}
	matchDist := max(l1, l2)/2 - 1
	if matchDist < 0 {
		matchDist = 0
	}

	s1Matches := make([]bool, l1)
	s2Matches := make([]bool, l2)

	matches := 0
	transpositions := 0

	for i := 0; i < l1; i++ {
		start := max(0, i-matchDist)
		end := min(l2-1, i+matchDist)
		for j := start; j <= end; j++ {
			if s2Matches[j] || s1[i] != s2[j] {
				continue
			}
			s1Matches[i] = true
			s2Matches[j] = true
			matches++
			break
		}
	}

	if matches == 0 {
		return 0.0
	}

	k := 0
	for i := 0; i < l1; i++ {
		if !s1Matches[i] {
			continue
		}
		for !s2Matches[k] {
			k++
		}
		if s1[i] != s2[k] {
			transpositions++
		}
		k++
	}

	m := float64(matches)
	return (m/float64(l1) + m/float64(l2) + (m-float64(transpositions)/2)/m) / 3
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// WithinPct returns true if a and b are within pct percent of each other.
func WithinPct(a, b, pct float64) bool {
	if a == 0 && b == 0 {
		return true
	}
	if a == 0 || b == 0 {
		return false
	}
	diff := math.Abs(a-b) / math.Max(a, b)
	return diff <= pct/100
}
