package stall_test

import (
	"errors"
	"slices"
	"testing"

	stall "market_stall"
)

func TestChipAndPinSaleIsChargedInPence(t *testing.T) {
	reader := &stall.ChipAndPin{}
	if err := stall.NewTill(reader).Sell(350); err != nil {
		t.Fatalf("Sell(350) = %v, want no error", err)
	}
	if got := reader.Charged(); !slices.Equal(got, []int{350}) {
		t.Errorf("Charged = %v, want [350]", got)
	}
}

func TestContactlessSaleIsPaidInPounds(t *testing.T) {
	reader := &stall.Contactless{LimitPounds: 100}
	if err := stall.NewTill(reader).Sell(350); err != nil {
		t.Fatalf("Sell(350) = %v, want no error", err)
	}
	if got := reader.Payments(); !slices.Equal(got, []float64{3.50}) {
		t.Errorf("Payments = %v, want [3.5]", got)
	}
}

func TestTakingsAddUpEverySale(t *testing.T) {
	till := stall.NewTill(&stall.ChipAndPin{})
	if err := till.Sell(350); err != nil {
		t.Fatal(err)
	}
	if err := till.Sell(120); err != nil {
		t.Fatal(err)
	}
	if got := till.Takings(); got != 470 {
		t.Errorf("Takings = %d, want 470", got)
	}
}

func TestDeclinedChipAndPinSaleIsNotTaken(t *testing.T) {
	till := stall.NewTill(&stall.ChipAndPin{})
	if err := till.Sell(0); !errors.Is(err, stall.ErrDeclined) {
		t.Errorf("Sell(0) = %v, want ErrDeclined", err)
	}
	if got := till.Takings(); got != 0 {
		t.Errorf("Takings = %d, want 0", got)
	}
}

func TestContactlessRefusesSalesOverItsLimit(t *testing.T) {
	till := stall.NewTill(&stall.Contactless{LimitPounds: 100})
	if err := till.Sell(10001); !errors.Is(err, stall.ErrOverLimit) {
		t.Errorf("Sell(10001) = %v, want ErrOverLimit", err)
	}
	if got := till.Takings(); got != 0 {
		t.Errorf("Takings = %d, want 0", got)
	}
}

func TestContactlessAcceptsASaleOfExactlyItsLimit(t *testing.T) {
	till := stall.NewTill(&stall.Contactless{LimitPounds: 100})
	if err := till.Sell(10000); err != nil {
		t.Errorf("Sell(10000) = %v, want no error", err)
	}
}
