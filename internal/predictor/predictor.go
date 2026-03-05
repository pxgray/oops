package predictor

import (
	"sort"
	"sync"
	"time"

	"github.com/graypatrick/oops/internal/command"
)

// Suggestion is a predicted correction.
type Suggestion struct {
	Value  string
	Score  float64
	Source string
}

// Predictor predicts corrections for a failed command.
type Predictor interface {
	Name() string
	Predict(cmd *command.Command, query string) ([]Suggestion, error)
}

// Aggregator fans out to all Predictors concurrently, deduplicates, and returns sorted results.
type Aggregator struct {
	predictors []Predictor
	Timeout    time.Duration
}

// NewAggregator creates a new Aggregator.
func NewAggregator(timeout time.Duration, predictors ...Predictor) *Aggregator {
	return &Aggregator{predictors: predictors, Timeout: timeout}
}

// Predict runs all predictors concurrently and returns deduplicated, sorted suggestions.
func (a *Aggregator) Predict(cmd *command.Command, query string) []Suggestion {
	type result struct {
		suggestions []Suggestion
		err         error
	}

	ch := make(chan result, len(a.predictors))
	for _, p := range a.predictors {
		p := p
		go func() {
			suggs, err := p.Predict(cmd, query)
			ch <- result{suggs, err}
		}()
	}

	timeout := a.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	var mu sync.Mutex
	seen := make(map[string]float64)
	var all []Suggestion

	for range a.predictors {
		select {
		case r := <-ch:
			if r.err == nil {
				mu.Lock()
				for _, s := range r.suggestions {
					if prev, ok := seen[s.Value]; !ok || s.Score > prev {
						seen[s.Value] = s.Score
						all = append(all, s)
					}
				}
				mu.Unlock()
			}
		case <-timer.C:
			goto done
		}
	}
done:
	// dedup by keeping highest score per value
	best := make(map[string]Suggestion)
	for _, s := range all {
		if prev, ok := best[s.Value]; !ok || s.Score > prev.Score {
			best[s.Value] = s
		}
	}
	deduped := make([]Suggestion, 0, len(best))
	for _, s := range best {
		deduped = append(deduped, s)
	}
	sort.Slice(deduped, func(i, j int) bool {
		return deduped[i].Score > deduped[j].Score
	})
	return deduped
}
