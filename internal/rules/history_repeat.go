package rules

import (
	"github.com/armon/go-radix"
	"github.com/graypatrick/oops/internal/command"
	"github.com/graypatrick/oops/internal/predictor"
)

type HistoryRepeatRule struct {
	historyTree *radix.Tree
	ngram       *predictor.NgramModel
}

func NewHistoryRepeatRule(historyTree *radix.Tree, ngram *predictor.NgramModel) *HistoryRepeatRule {
	return &HistoryRepeatRule{historyTree: historyTree, ngram: ngram}
}

func (r *HistoryRepeatRule) Name() string  { return "history_repeat" }
func (r *HistoryRepeatRule) Priority() int { return 60 }
func (r *HistoryRepeatRule) Match(_ *command.Command) bool {
	return true // catch-all
}

func (r *HistoryRepeatRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	name := cmd.CommandName()

	// N-gram suggestions
	ngramSuggs := r.ngram.Predict(name, 3)
	var candidates []Candidate
	for _, s := range ngramSuggs {
		candidates = append(candidates, Candidate{
			Script:      s.Value,
			Description: "From history pattern",
			Confidence:  s.Score,
			Source:      r.Name(),
		})
	}

	// History prefix suggestions
	histSuggs := predictor.PrefixSearchHistory(r.historyTree, name, 3)
	for _, s := range histSuggs {
		candidates = append(candidates, Candidate{
			Script:      s.Value,
			Description: "Frequent command",
			Confidence:  s.Score * 0.5,
			Source:      r.Name(),
		})
	}

	return candidates, nil
}
