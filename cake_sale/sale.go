package bakesale

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

type Sale struct {
	takings map[string]int
}

func NewSale() *Sale {
	return &Sale{takings: map[string]int{}}
}

func (s *Sale) Record(stall string, pence int) error {
	if pence <= 0 {
		return fmt.Errorf("sale of %dp at %s: amount must be positive", pence, stall)
	}
	s.takings[stall] += pence
	return nil
}

func (s *Sale) Takings() map[string]int {
	return maps.Clone(s.takings)
}

func (s *Sale) Total() int {
	total := 0
	for _, pence := range s.takings {
		total += pence
	}
	return total
}

func (s *Sale) TopStalls(n int) []string {
	stalls := slices.Collect(maps.Keys(s.takings))
	slices.SortFunc(stalls, func(a, b string) int {
		if c := cmp.Compare(s.takings[b], s.takings[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	return stalls[:min(n, len(stalls))]
}

func FormatPence(pence int) string {
	return fmt.Sprintf("£%d.%02d", pence/100, pence%100)
}
