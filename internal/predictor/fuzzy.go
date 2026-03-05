package predictor

import (
	"sort"

	"github.com/hbollon/go-edlib"
)

// JaroWinkler returns the Jaro-Winkler similarity between a and b (0.0–1.0).
func JaroWinkler(a, b string) float64 {
	score, err := edlib.StringsSimilarity(a, b, edlib.JaroWinkler)
	if err != nil {
		return 0
	}
	return float64(score)
}

// FuzzyMatch ranks candidates by Jaro-Winkler similarity to query and returns the top n.
func FuzzyMatch(query string, candidates []string, topN int) []Suggestion {
	type scored struct {
		value string
		score float64
	}
	results := make([]scored, 0, len(candidates))
	for _, c := range candidates {
		score := JaroWinkler(query, c)
		if score > 0.5 {
			results = append(results, scored{c, score})
		}
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})
	if topN > 0 && len(results) > topN {
		results = results[:topN]
	}
	suggs := make([]Suggestion, len(results))
	for i, r := range results {
		suggs[i] = Suggestion{Value: r.value, Score: r.score, Source: "fuzzy"}
	}
	return suggs
}
