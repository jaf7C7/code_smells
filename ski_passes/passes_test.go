package passes_test

import (
	"slices"
	"testing"

	passes "ski_passes"
)

func TestPricesInPenceByKind(t *testing.T) {
	cases := []struct {
		kind passes.Kind
		want int
	}{
		{passes.Day, 5500},
		{passes.Week, 29000},
		{passes.Season, 79000},
	}
	for _, c := range cases {
		t.Run(c.kind.String(), func(t *testing.T) {
			if got := (passes.Pass{Kind: c.kind}).Price(); got != c.want {
				t.Errorf("Price = %d, want %d", got, c.want)
			}
		})
	}
}

func TestChildrenPayHalf(t *testing.T) {
	if got := (passes.Pass{Kind: passes.Week, Child: true}).Price(); got != 14500 {
		t.Errorf("Price = %d, want 14500", got)
	}
}

func TestDaysValidByKind(t *testing.T) {
	cases := []struct {
		kind passes.Kind
		want int
	}{
		{passes.Day, 1},
		{passes.Week, 6},
		{passes.Season, 120},
	}
	for _, c := range cases {
		t.Run(c.kind.String(), func(t *testing.T) {
			if got := (passes.Pass{Kind: c.kind}).DaysValid(); got != c.want {
				t.Errorf("DaysValid = %d, want %d", got, c.want)
			}
		})
	}
}

func TestOnlySeasonPassesReachTheGlacier(t *testing.T) {
	week := (passes.Pass{Kind: passes.Week}).Areas()
	if want := []string{"nursery slopes", "main bowl"}; !slices.Equal(week, want) {
		t.Errorf("week Areas = %v, want %v", week, want)
	}
	season := (passes.Pass{Kind: passes.Season}).Areas()
	if want := []string{"nursery slopes", "main bowl", "glacier"}; !slices.Equal(season, want) {
		t.Errorf("season Areas = %v, want %v", season, want)
	}
}

func TestUnknownKindsPanic(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Price of an unknown kind did not panic")
		}
	}()
	passes.Pass{Kind: passes.Kind(7)}.Price()
}

func TestSummaryDescribesThePass(t *testing.T) {
	pass := passes.Pass{Holder: "Ines", Kind: passes.Day, Child: true}
	want := "Ines: day pass, £27.50, 1 days, nursery slopes and main bowl"
	if got := pass.Summary(); got != want {
		t.Errorf("Summary = %q, want %q", got, want)
	}
}
