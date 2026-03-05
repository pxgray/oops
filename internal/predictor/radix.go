package predictor

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/armon/go-radix"
	"github.com/graypatrick/oops/internal/history"
)

// HistoryNode stores frequency and recency data for a history entry.
type HistoryNode struct {
	Frequency int
	LastSeen  time.Time
}

// BuildPathTree walks PATH dirs and inserts each executable name.
// First occurrence wins (earlier PATH entry).
func BuildPathTree(pathEnv string) (*radix.Tree, error) {
	t := radix.New()
	seen := make(map[string]bool)

	dirs := filepath.SplitList(pathEnv)
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if seen[name] {
				continue
			}
			// check executable
			info, err := e.Info()
			if err != nil {
				continue
			}
			if info.Mode()&0o111 != 0 {
				t.Insert(name, filepath.Join(dir, name))
				seen[name] = true
			}
		}
	}
	return t, nil
}

// AllPathCommands returns all command names in the path tree.
func AllPathCommands(t *radix.Tree) []string {
	var names []string
	t.Walk(func(key string, _ interface{}) bool {
		names = append(names, key)
		return false
	})
	return names
}

// BuildHistoryTree builds a radix tree from history entries.
// key = full command string, value = *HistoryNode
func BuildHistoryTree(entries []history.Entry) *radix.Tree {
	t := radix.New()
	nodeMap := make(map[string]*HistoryNode)

	for _, e := range entries {
		cmd := strings.TrimSpace(e.Command)
		if cmd == "" {
			continue
		}
		if n, ok := nodeMap[cmd]; ok {
			n.Frequency++
			if e.When.After(n.LastSeen) {
				n.LastSeen = e.When
			}
		} else {
			n := &HistoryNode{Frequency: 1, LastSeen: e.When}
			nodeMap[cmd] = n
			t.Insert(cmd, n)
		}
	}
	return t
}

// ScoreFromFrequency computes a 0–1 score from frequency and recency.
func ScoreFromFrequency(freq int, lastSeen time.Time) float64 {
	freqScore := math.Log1p(float64(freq)) / math.Log1p(1000)
	var recencyScore float64
	if lastSeen.IsZero() {
		recencyScore = 0.3
	} else {
		recencyScore = math.Exp(-time.Since(lastSeen).Hours() / (24 * 7))
	}
	return 0.6*freqScore + 0.4*recencyScore
}

// PrefixSearchHistory returns history suggestions matching the given prefix, sorted by score.
func PrefixSearchHistory(t *radix.Tree, prefix string, maxResults int) []Suggestion {
	var results []Suggestion
	t.WalkPrefix(prefix, func(key string, val interface{}) bool {
		node := val.(*HistoryNode)
		score := ScoreFromFrequency(node.Frequency, node.LastSeen)
		results = append(results, Suggestion{
			Value:  key,
			Score:  score,
			Source: "radix_history",
		})
		return false
	})
	// sort by score descending
	for i := 1; i < len(results); i++ {
		for j := i; j > 0 && results[j].Score > results[j-1].Score; j-- {
			results[j], results[j-1] = results[j-1], results[j]
		}
	}
	if maxResults > 0 && len(results) > maxResults {
		results = results[:maxResults]
	}
	return results
}
