package moorings_test

import (
	"testing"

	moorings "boat_moorings"
)

func visit(nights int) moorings.Visit {
	return moorings.Visit{Boat: "Kittiwake", LengthMetres: 10, Nights: nights}
}

func TestChargesByLengthPerNightPlusVAT(t *testing.T) {
	got := moorings.Harbour{VATPercent: 20}.Fee(visit(3))
	if want := 10 * 250 * 3 * 120 / 100; got != want {
		t.Errorf("Fee = %d, want %d", got, want)
	}
}

func TestMultihullsPayHalfAsMuchAgain(t *testing.T) {
	v := visit(3)
	v.Multihull = true
	got := moorings.Harbour{VATPercent: 0}.Fee(v)
	if want := (2500 + 1250) * 3; got != want {
		t.Errorf("Fee = %d, want %d", got, want)
	}
}

func TestShorePowerIsChargedPerNight(t *testing.T) {
	v := visit(3)
	v.ShorePower = true
	got := moorings.Harbour{VATPercent: 0}.Fee(v)
	if want := (2500 + 500) * 3; got != want {
		t.Errorf("Fee = %d, want %d", got, want)
	}
}

func TestEveryWeekIncludesOneFreeNight(t *testing.T) {
	got := moorings.Harbour{VATPercent: 0}.Fee(visit(7))
	if want := 2500 * 6; got != want {
		t.Errorf("Fee = %d, want %d", got, want)
	}
}

func TestSixNightsAreAllCharged(t *testing.T) {
	got := moorings.Harbour{VATPercent: 0}.Fee(visit(6))
	if want := 2500 * 6; got != want {
		t.Errorf("Fee = %d, want %d", got, want)
	}
}

func TestExtendingAVisitAddsNights(t *testing.T) {
	v := visit(3)
	v.Extend(4)
	got := moorings.Harbour{VATPercent: 0}.Fee(v)
	if want := 2500 * 6; got != want {
		t.Errorf("Fee = %d, want %d", got, want)
	}
}
