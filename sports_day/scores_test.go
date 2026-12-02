package sportsday_test

import (
	"slices"
	"testing"

	sportsday "sports_day"
)

func houses() map[string]string {
	return map[string]string{
		"Amir": "Oak", "Bea": "Ash", "Cal": "Elm", "Dina": "Oak", "Ed": "Ash",
	}
}

func scored(races ...sportsday.Race) *sportsday.Scorer {
	var s sportsday.Scorer
	s.LoadHouses(houses())
	s.LoadRaces(races)
	s.Tally()
	return &s
}

func TestFirstSecondAndThirdScoreFiveThreeAndOne(t *testing.T) {
	s := scored(sportsday.Race{Event: "Egg and spoon", Finishers: []string{"Amir", "Bea", "Cal"}})
	got := []int{s.Points("Oak"), s.Points("Ash"), s.Points("Elm")}
	if want := []int{5, 3, 1}; !slices.Equal(got, want) {
		t.Errorf("Oak, Ash, Elm points = %v, want %v", got, want)
	}
}

func TestFinishingFourthScoresNothing(t *testing.T) {
	s := scored(sportsday.Race{Event: "Sack race", Finishers: []string{"Amir", "Bea", "Cal", "Ed"}})
	if got := s.Points("Ash"); got != 3 {
		t.Errorf("Ash points = %d, want 3 (Bea second, Ed fourth)", got)
	}
}

func TestPointsAddUpAcrossRaces(t *testing.T) {
	s := scored(
		sportsday.Race{Event: "Egg and spoon", Finishers: []string{"Amir", "Bea"}},
		sportsday.Race{Event: "Sack race", Finishers: []string{"Dina", "Cal"}},
	)
	if got := s.Points("Oak"); got != 10 {
		t.Errorf("Oak points = %d, want 10", got)
	}
}

func TestRacesCanBeLoadedInBatches(t *testing.T) {
	var s sportsday.Scorer
	s.LoadHouses(houses())
	s.LoadRaces([]sportsday.Race{{Event: "Egg and spoon", Finishers: []string{"Bea"}}})
	s.LoadRaces([]sportsday.Race{{Event: "Sack race", Finishers: []string{"Ed"}}})
	s.Tally()
	if got := s.Points("Ash"); got != 10 {
		t.Errorf("Ash points = %d, want 10", got)
	}
}

func TestStandingsPutTheMostPointsFirstAndTiesInNameOrder(t *testing.T) {
	s := scored(
		sportsday.Race{Event: "Egg and spoon", Finishers: []string{"Bea", "Amir", "Cal"}},
		sportsday.Race{Event: "Sack race", Finishers: []string{"Dina", "Ed", "Cal"}},
	)
	got := s.Standings()
	if want := []string{"Ash", "Oak", "Elm"}; !slices.Equal(got, want) {
		t.Errorf("Standings = %v, want %v (Ash 8, Oak 8, Elm 2)", got, want)
	}
}
