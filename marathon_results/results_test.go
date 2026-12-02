package results_test

import (
	"slices"
	"testing"
	"time"

	results "marathon_results"
)

func hm(hours, minutes int) time.Duration {
	return time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute
}

func entrants() []results.Runner {
	return []results.Runner{
		{Bib: 101, Name: "Asha", Club: "Harriers", Time: hm(3, 12)},
		{Bib: 102, Name: "Bram", Club: "Striders", Time: hm(2, 58)},
		{Bib: 103, Name: "Cleo", Club: "Harriers", Time: hm(3, 40)},
		{Bib: 104, Name: "Dev", Club: "Athletic", Time: hm(3, 5)},
	}
}

func names(runners []results.Runner) []string {
	var names []string
	for _, r := range runners {
		names = append(names, r.Name)
	}
	return names
}

func TestFindsARunnerByBibNumber(t *testing.T) {
	got, ok := results.FindByBib(entrants(), 103)
	if !ok || got.Name != "Cleo" {
		t.Errorf("FindByBib(103) = %v, %v, want Cleo, true", got.Name, ok)
	}
}

func TestReportsAnUnknownBibNumber(t *testing.T) {
	if _, ok := results.FindByBib(entrants(), 100); ok {
		t.Error("FindByBib(100) found a runner, want none")
	}
}

func TestRanksRunnersFastestFirst(t *testing.T) {
	got := names(results.Ranked(entrants()))
	if want := []string{"Bram", "Dev", "Asha", "Cleo"}; !slices.Equal(got, want) {
		t.Errorf("Ranked = %v, want %v", got, want)
	}
}

func TestRunnersWithTheSameTimeKeepTheirEntryOrder(t *testing.T) {
	tied := []results.Runner{
		{Name: "Ada", Time: hm(3, 30)}, {Name: "Ben", Time: hm(3, 0)},
		{Name: "Cal", Time: hm(3, 30)}, {Name: "Dot", Time: hm(3, 0)},
		{Name: "Eve", Time: hm(3, 30)}, {Name: "Fin", Time: hm(3, 0)},
		{Name: "Gil", Time: hm(3, 30)}, {Name: "Hana", Time: hm(3, 0)},
		{Name: "Ivo", Time: hm(3, 30)}, {Name: "Jo", Time: hm(3, 0)},
		{Name: "Kit", Time: hm(3, 30)}, {Name: "Lou", Time: hm(3, 0)},
		{Name: "Mo", Time: hm(3, 30)}, {Name: "Ned", Time: hm(3, 0)},
	}
	got := names(results.Ranked(tied))
	want := []string{
		"Ben", "Dot", "Fin", "Hana", "Jo", "Lou", "Ned",
		"Ada", "Cal", "Eve", "Gil", "Ivo", "Kit", "Mo",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Ranked = %v, want %v", got, want)
	}
}

func TestRankingLeavesTheEntryListAlone(t *testing.T) {
	entries := entrants()
	results.Ranked(entries)
	if !slices.Equal(entries, entrants()) {
		t.Errorf("entries changed to %v", names(entries))
	}
}

func TestWinnerIsTheFastestRunner(t *testing.T) {
	if got := results.Winner(entrants()); got.Name != "Bram" {
		t.Errorf("Winner = %v, want Bram", got.Name)
	}
}

func TestListsEachClubOnceInAlphabeticalOrder(t *testing.T) {
	got := results.Clubs(entrants())
	if want := []string{"Athletic", "Harriers", "Striders"}; !slices.Equal(got, want) {
		t.Errorf("Clubs = %v, want %v", got, want)
	}
}

func TestKnowsWhetherAClubHasEnteredAnyRunners(t *testing.T) {
	if !results.ClubEntered(entrants(), "Striders") {
		t.Error("ClubEntered(Striders) = false, want true")
	}
	if results.ClubEntered(entrants(), "Joggers") {
		t.Error("ClubEntered(Joggers) = true, want false")
	}
}
