package billing_test

import (
	"testing"

	"dog_walking/billing"
)

func TestChargesFifteenPoundsAWalk(t *testing.T) {
	if got, want := billing.Invoice("Ana", 3), "Ana: 3 walks, £45.00"; got != want {
		t.Errorf("Invoice = %q, want %q", got, want)
	}
}

func TestASingleWalk(t *testing.T) {
	if got, want := billing.Invoice("Ana", 1), "Ana: 1 walk, £15.00"; got != want {
		t.Errorf("Invoice = %q, want %q", got, want)
	}
}

func TestRegularsGetTwoPoundsOffEachWalkFromTheTenth(t *testing.T) {
	if got, want := billing.Invoice("Ana", 10), "Ana: 10 walks, £130.00"; got != want {
		t.Errorf("Invoice = %q, want %q", got, want)
	}
	if got, want := billing.Invoice("Ana", 9), "Ana: 9 walks, £135.00"; got != want {
		t.Errorf("Invoice = %q, want %q", got, want)
	}
}
