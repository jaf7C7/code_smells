package ballot

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

type Result struct {
	Candidate string
	Votes     int
	Share     float64
}

type Count struct {
	votes  map[string]int
	spoilt int
}

func NewCount(candidates ...string) *Count {
	votes := map[string]int{}
	for _, name := range candidates {
		votes[name] = 0
	}
	return &Count{votes: votes}
}

func (c *Count) Cast(candidate string) error {
	if _, ok := c.votes[candidate]; !ok {
		return fmt.Errorf("%s is not standing", candidate)
	}
	c.votes[candidate]++
	return nil
}

func (c *Count) Spoil() {
	c.spoilt++
}

func (c *Count) Spoilt() int {
	return c.spoilt
}

func (c *Count) Votes(candidate string) int {
	return c.votes[candidate]
}

func (c *Count) Valid() int {
	total := 0
	for _, n := range c.votes {
		total += n
	}
	return total
}

func (c *Count) Results() []Result {
	valid := c.Valid()
	var results []Result
	for name, n := range c.votes {
		share := 0.0
		if valid > 0 {
			share = math.Round(float64(n)/float64(valid)*1000) / 10
		}
		results = append(results, Result{Candidate: name, Votes: n, Share: share})
	}
	slices.SortFunc(results, func(a, b Result) int {
		if c := cmp.Compare(b.Votes, a.Votes); c != 0 {
			return c
		}
		return cmp.Compare(a.Candidate, b.Candidate)
	})
	return results
}

func (c *Count) Winner() (string, bool) {
	results := c.Results()
	if len(results) == 0 || results[0].Votes == 0 {
		return "", false
	}
	if len(results) > 1 && results[1].Votes == results[0].Votes {
		return "", false
	}
	return results[0].Candidate, true
}
