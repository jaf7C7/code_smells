package league_test

import (
	"testing"

	league "bowling_league"
)

func TestNoHandicapUntilThreeGamesHaveBeenPlayed(t *testing.T) {
	if got := league.Handicap([]int{120, 130}); got != 0 {
		t.Errorf("Handicap after two games = %d, want 0", got)
	}
}

func TestHandicapIsNinetyPercentOfTheGapBelowTwoTwenty(t *testing.T) {
	got := league.Handicap([]int{150, 160, 170})
	if want := (220 - 160) * 90 / 100; got != want {
		t.Errorf("Handicap = %d, want %d", got, want)
	}
}

func TestTheAverageIsRoundedDown(t *testing.T) {
	got := league.Handicap([]int{150, 150, 151})
	if want := (220 - 150) * 90 / 100; got != want {
		t.Errorf("Handicap = %d, want %d", got, want)
	}
}

func TestTheHandicapIsRoundedDown(t *testing.T) {
	if got := league.Handicap([]int{171, 171, 171}); got != 44 {
		t.Errorf("Handicap = %d, want 44 (90%% of 49, rounded down)", got)
	}
}

func TestOnlyTheLatestNineGamesCount(t *testing.T) {
	games := []int{100, 100, 100, 200, 200, 200, 200, 200, 200, 200, 200, 200}
	got := league.Handicap(games)
	if want := (220 - 200) * 90 / 100; got != want {
		t.Errorf("Handicap = %d, want %d", got, want)
	}
}

func TestBowlersAveragingAboveTwoTwentyGetNoHandicap(t *testing.T) {
	if got := league.Handicap([]int{230, 240, 250}); got != 0 {
		t.Errorf("Handicap = %d, want 0", got)
	}
}

func TestAPointForEachGameWonWithHandicapAdded(t *testing.T) {
	home := league.Side{Games: []int{180, 160, 130}, Handicap: 20}
	away := league.Side{Games: []int{195, 175, 160}, Handicap: 0}
	homePoints, awayPoints := league.MatchPoints(home, away)
	if homePoints != 2 || awayPoints != 1 {
		t.Errorf("MatchPoints = %d-%d, want 2-1 (games 1 and 2 to home, game 3 to away; series tied)", homePoints, awayPoints)
	}
}

func TestTheHigherSeriesTotalWinsTwoMorePoints(t *testing.T) {
	home := league.Side{Games: []int{200, 150, 210}}
	away := league.Side{Games: []int{190, 160, 180}}
	homePoints, awayPoints := league.MatchPoints(home, away)
	if homePoints != 4 || awayPoints != 1 {
		t.Errorf("MatchPoints = %d-%d, want 4-1", homePoints, awayPoints)
	}
}

func TestDrawnGamesScoreNothing(t *testing.T) {
	home := league.Side{Games: []int{150, 170}}
	away := league.Side{Games: []int{150, 160}}
	homePoints, awayPoints := league.MatchPoints(home, away)
	if homePoints != 3 || awayPoints != 0 {
		t.Errorf("MatchPoints = %d-%d, want 3-0", homePoints, awayPoints)
	}
}
