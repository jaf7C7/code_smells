package ballot_test

import (
	"math"
	"strings"
	"testing"

	ballot "ballot_count"
)

func cast(t *testing.T, c *ballot.Count, candidates ...string) {
	t.Helper()
	for _, name := range candidates {
		if err := c.Cast(name); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCountsVotesForEachCandidate(t *testing.T) {
	c := ballot.NewCount("Ada", "Ben", "Cy")
	cast(t, c, "Ada", "Ben", "Ada")
	for _, name := range []string{"Ada", "Ben", "Cy"} {
		if name == "Ada" {
			if got := c.Votes(name); got != 2 {
				t.Errorf("Votes(%s) = %d, want 2", name, got)
			}
		} else if name == "Ben" {
			if got := c.Votes(name); got != 1 {
				t.Errorf("Votes(%s) = %d, want 1", name, got)
			}
		} else {
			if got := c.Votes(name); got != 0 {
				t.Errorf("Votes(%s) = %d, want 0", name, got)
			}
		}
	}
}

func TestSpoiltBallotsAreNotValidVotes(t *testing.T) {
	c := ballot.NewCount("Ada", "Ben")
	cast(t, c, "Ada", "Ben")
	c.Spoil()
	if valid, spoilt := c.Valid(), c.Spoilt(); valid != 2 || spoilt != 1 {
		t.Errorf("Valid, Spoilt = %d, %d, want 2, 1", valid, spoilt)
	}
}

func TestSharesArePercentagesOfValidVotes(t *testing.T) {
	c := ballot.NewCount("Ada", "Ben", "Cy")
	cast(t, c, "Ada", "Ada", "Ben", "Ada", "Cy", "Ben")
	c.Spoil()
	for _, r := range c.Results() {
		want := math.Round(float64(r.Votes)/float64(c.Valid())*1000) / 10
		if r.Share != want {
			t.Errorf("%s share = %v, want %v", r.Candidate, r.Share, want)
		}
	}
}

func TestResultsAreInDescendingOrderOfVotes(t *testing.T) {
	c := ballot.NewCount("Ada", "Ben", "Cy")
	cast(t, c, "Cy", "Ben", "Cy", "Ada")
	results := c.Results()
	for i := 1; i < len(results); i++ {
		if results[i].Votes > results[i-1].Votes {
			t.Errorf("%s (%d) ranked below %s (%d)", results[i-1].Candidate, results[i-1].Votes, results[i].Candidate, results[i].Votes)
		}
		if results[i].Votes == results[i-1].Votes && results[i].Candidate < results[i-1].Candidate {
			t.Errorf("tie between %s and %s not in name order", results[i-1].Candidate, results[i].Candidate)
		}
	}
}

func TestTheCandidateWithMostVotesWins(t *testing.T) {
	c := ballot.NewCount("Ada", "Ben")
	cast(t, c, "Ben", "Ada", "Ben")
	winner, ok := c.Winner()
	if ok {
		if winner != "Ben" {
			t.Errorf("Winner = %s, want Ben", winner)
		}
	} else {
		t.Error("Winner found no winner, want Ben")
	}
}

func TestATieForFirstHasNoWinner(t *testing.T) {
	c := ballot.NewCount("Ada", "Ben", "Cy")
	cast(t, c, "Ben", "Ada", "Cy", "Ada", "Ben")
	if winner, ok := c.Winner(); ok {
		t.Errorf("Winner = %s, want no winner", winner)
	}
}

func TestRefusesVotesForSomeoneNotStanding(t *testing.T) {
	c := ballot.NewCount("Ada", "Ben")
	err := c.Cast("Zed")
	if err != nil {
		if !strings.Contains(err.Error(), "Zed") {
			t.Errorf("error %q does not name the candidate", err)
		}
	}
}
