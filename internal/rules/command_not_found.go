package rules

import (
	"strings"

	"github.com/armon/go-radix"
	"github.com/graypatrick/oops/internal/command"
	"github.com/graypatrick/oops/internal/predictor"
)

type CommandNotFoundRule struct {
	pathTree    *radix.Tree
	bkTree      *predictor.BKTree
	historyTree *radix.Tree
}

func NewCommandNotFoundRule(pathTree *radix.Tree, bkTree *predictor.BKTree, historyTree *radix.Tree) *CommandNotFoundRule {
	return &CommandNotFoundRule{
		pathTree:    pathTree,
		bkTree:      bkTree,
		historyTree: historyTree,
	}
}

func (r *CommandNotFoundRule) Name() string     { return "command_not_found" }
func (r *CommandNotFoundRule) Priority() int    { return 10 }

func (r *CommandNotFoundRule) Match(cmd *command.Command) bool {
	if cmd.ExitCode == 127 {
		return true
	}
	out := strings.ToLower(cmd.Output)
	return strings.Contains(out, "command not found") ||
		strings.Contains(out, "no such file or directory") && cmd.ExitCode != 0
}

func (r *CommandNotFoundRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	query := cmd.CommandName()
	if query == "" {
		return nil, nil
	}
	args := strings.Join(cmd.Args(), " ")
	if args != "" {
		args = " " + args
	}

	maxDist := predictor.MaxEditDist(query)
	bkMatches := r.bkTree.Search(query, maxDist)

	// Score each BK match: distance is primary, JW is tiebreaker.
	// confidence = 1/(1+dist) * 0.7 + JW * 0.3
	type scored struct {
		word       string
		confidence float64
	}
	var results []scored
	seen := make(map[string]bool)
	for _, m := range bkMatches {
		if seen[m.Word] {
			continue
		}
		seen[m.Word] = true
		jw := predictor.JaroWinkler(query, m.Word)
		conf := (1.0/float64(1+m.Distance))*0.7 + jw*0.3
		// Boost anagrams (same chars, different order) — likely transposition typos
		if isAnagram(query, m.Word) {
			conf += 0.15
		}
		results = append(results, scored{m.Word, conf})
	}

	// Also include JW-only candidates from prefix search (lower weight)
	var prefixNames []string
	prefix := query
	if len(prefix) > 3 {
		prefix = prefix[:3]
	}
	r.pathTree.WalkPrefix(prefix, func(key string, _ interface{}) bool {
		if !seen[key] {
			prefixNames = append(prefixNames, key)
		}
		return false
	})
	for _, s := range predictor.FuzzyMatch(query, prefixNames, 5) {
		if !seen[s.Value] {
			seen[s.Value] = true
			results = append(results, scored{s.Value, s.Score * 0.5})
		}
	}

	// Sort by confidence descending
	for i := 1; i < len(results); i++ {
		for j := i; j > 0 && results[j].confidence > results[j-1].confidence; j-- {
			results[j], results[j-1] = results[j-1], results[j]
		}
	}
	if len(results) > 5 {
		results = results[:5]
	}

	var candidates []Candidate
	for _, s := range results {
		newScript := s.word + args
		confidence := s.confidence

		// Boost with history
		histResults := predictor.PrefixSearchHistory(r.historyTree, s.word, 1)
		if len(histResults) > 0 {
			confidence = min64(confidence+histResults[0].Score*0.1, 1.0)
		}

		candidates = append(candidates, Candidate{
			Script:      newScript,
			Description: "Did you mean " + s.word + "?",
			Confidence:  confidence,
			Source:      r.Name(),
		})
	}
	return candidates, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func min64(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// isAnagram returns true if a and b contain the same characters in any order.
func isAnagram(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	counts := make(map[rune]int, len(a))
	for _, c := range a {
		counts[c]++
	}
	for _, c := range b {
		counts[c]--
		if counts[c] < 0 {
			return false
		}
	}
	return true
}
