package allotments_test

import (
	"slices"
	"testing"

	allotments "allotment_plots"
)

func emptySite(t *testing.T) {
	t.Helper()
	allotments.Tenants = map[int]string{}
	allotments.WaitingList = nil
}

func fullSite(t *testing.T) {
	t.Helper()
	emptySite(t)
	allotments.Apply("Ada")
	allotments.Apply("Bo")
	allotments.Apply("Cy")
	allotments.Apply("Di")
}

func TestApplicantsGetTheLowestFreePlot(t *testing.T) {
	emptySite(t)
	allotments.Apply("Ada")
	allotments.Apply("Bo")
	if got := allotments.Tenants[2]; got != "Bo" {
		t.Errorf("plot 2 tenant = %q, want Bo", got)
	}
}

func TestApplicantsJoinTheWaitingListWhenThePlotsAreFull(t *testing.T) {
	fullSite(t)
	allotments.Apply("Eve")
	if got := allotments.Position("Eve"); got != 1 {
		t.Errorf("Position(Eve) = %d, want 1", got)
	}
}

func TestAGivenUpPlotGoesToTheFirstPersonWaiting(t *testing.T) {
	fullSite(t)
	allotments.Apply("Eve")
	allotments.Apply("Fin")
	allotments.GiveUp(3)
	if got := allotments.Tenants[3]; got != "Eve" {
		t.Errorf("plot 3 tenant = %q, want Eve", got)
	}
	if got := allotments.Position("Fin"); got != 1 {
		t.Errorf("Position(Fin) = %d, want 1", got)
	}
}

func TestAGivenUpPlotIsFreeWhenNobodyIsWaiting(t *testing.T) {
	fullSite(t)
	allotments.GiveUp(2)
	if got, want := allotments.FreePlots(), []int{2}; !slices.Equal(got, want) {
		t.Errorf("FreePlots = %v, want %v", got, want)
	}
}

func TestAnEvictedPlotIsFreeEvenWithPeopleWaiting(t *testing.T) {
	fullSite(t)
	allotments.Apply("Eve")
	allotments.Evict(4)
	if got, want := allotments.FreePlots(), []int{4}; !slices.Equal(got, want) {
		t.Errorf("FreePlots = %v, want %v", got, want)
	}
}

func TestTheCommitteeCanMoveSomeoneToTheFrontOfTheQueue(t *testing.T) {
	fullSite(t)
	allotments.Apply("Eve")
	allotments.Apply("Fin")
	allotments.Apply("Gil")
	allotments.Prioritise("Gil")
	got := []int{allotments.Position("Gil"), allotments.Position("Eve"), allotments.Position("Fin")}
	if want := []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("positions of Gil, Eve, Fin = %v, want %v", got, want)
	}
}

func TestSomeoneNotWaitingHasNoPosition(t *testing.T) {
	emptySite(t)
	if got := allotments.Position("Zed"); got != 0 {
		t.Errorf("Position(Zed) = %d, want 0", got)
	}
}
