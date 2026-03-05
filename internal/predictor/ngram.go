package predictor

import (
	"sort"
	"strings"

	"github.com/graypatrick/oops/internal/command"
	"github.com/graypatrick/oops/internal/history"
)

// NgramModel is a bigram model: prev_cmd_name -> next_cmd -> count.
type NgramModel struct {
	bigrams map[string]map[string]int
}

// BuildNgramModel builds a bigram model from history entries.
func BuildNgramModel(entries []history.Entry) *NgramModel {
	bigrams := make(map[string]map[string]int)
	for i := 1; i < len(entries); i++ {
		prev := commandName(entries[i-1].Command)
		next := entries[i].Command
		if prev == "" || next == "" {
			continue
		}
		if bigrams[prev] == nil {
			bigrams[prev] = make(map[string]int)
		}
		bigrams[prev][next]++
	}
	return &NgramModel{bigrams: bigrams}
}

// Predict returns suggestions based on what command typically follows cmdName.
func (m *NgramModel) Predict(cmdName string, topN int) []Suggestion {
	nexts, ok := m.bigrams[cmdName]
	if !ok {
		return nil
	}
	type pair struct {
		cmd   string
		count int
	}
	pairs := make([]pair, 0, len(nexts))
	total := 0
	for cmd, cnt := range nexts {
		pairs = append(pairs, pair{cmd, cnt})
		total += cnt
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].count > pairs[j].count
	})
	if topN > 0 && len(pairs) > topN {
		pairs = pairs[:topN]
	}
	suggs := make([]Suggestion, len(pairs))
	for i, p := range pairs {
		score := float64(p.count) / float64(total)
		if score > 0.4 {
			score = 0.4
		}
		suggs[i] = Suggestion{Value: p.cmd, Score: score, Source: "ngram"}
	}
	return suggs
}

// Name implements Predictor.
func (m *NgramModel) Name() string { return "ngram" }

// PredictForCmd implements Predictor interface.
func (m *NgramModel) PredictForCmd(cmd *command.Command, query string) ([]Suggestion, error) {
	return m.Predict(query, 5), nil
}

func commandName(script string) string {
	parts := strings.Fields(script)
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}
