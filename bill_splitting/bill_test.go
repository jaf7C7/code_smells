package splitter_test

import (
	"maps"
	"testing"

	splitter "bill_splitting"
)

func TestSharedDishesAreSplitEvenly(t *testing.T) {
	bill, err := splitter.NewBill(10, "Ana", "Ben", "Cy")
	if err != nil {
		t.Fatalf("NewBill: %v", err)
	}
	bill.AddShared(3000)
	want := map[string]int{"Ana": 1100, "Ben": 1100, "Cy": 1100}
	if got := bill.Shares(); !maps.Equal(got, want) {
		t.Errorf("Shares = %v, want %v", got, want)
	}
}

func TestLeftoverPenniesGoToTheFirstDiners(t *testing.T) {
	bill, err := splitter.NewBill(10, "Ana", "Ben", "Cy")
	if err != nil {
		t.Fatalf("NewBill: %v", err)
	}
	bill.AddShared(1003)
	want := map[string]int{"Ana": 369, "Ben": 367, "Cy": 367}
	if got := bill.Shares(); !maps.Equal(got, want) {
		t.Errorf("Shares = %v, want %v", got, want)
	}
}

func TestEachDinerPaysForTheirOwnDishes(t *testing.T) {
	bill, err := splitter.NewBill(10, "Ana", "Ben", "Cy")
	if err != nil {
		t.Fatalf("NewBill: %v", err)
	}
	if err := bill.AddFor("Ana", 1200); err != nil {
		t.Fatalf("AddFor(Ana): %v", err)
	}
	if err := bill.AddFor("Ben", 1500); err != nil {
		t.Fatalf("AddFor(Ben): %v", err)
	}
	if err := bill.AddFor("Cy", 900); err != nil {
		t.Fatalf("AddFor(Cy): %v", err)
	}
	want := map[string]int{"Ana": 1320, "Ben": 1650, "Cy": 990}
	if got := bill.Shares(); !maps.Equal(got, want) {
		t.Errorf("Shares = %v, want %v", got, want)
	}
}

func TestADinersDishesAddUp(t *testing.T) {
	bill, err := splitter.NewBill(10, "Ana", "Ben", "Cy")
	if err != nil {
		t.Fatalf("NewBill: %v", err)
	}
	if err := bill.AddFor("Ana", 1200); err != nil {
		t.Fatalf("AddFor(Ana): %v", err)
	}
	if err := bill.AddFor("Ana", 300); err != nil {
		t.Fatalf("AddFor(Ana): %v", err)
	}
	want := map[string]int{"Ana": 1650, "Ben": 0, "Cy": 0}
	if got := bill.Shares(); !maps.Equal(got, want) {
		t.Errorf("Shares = %v, want %v", got, want)
	}
}

func TestSharesAddSharedAndOwnDishes(t *testing.T) {
	bill, err := splitter.NewBill(10, "Ana", "Ben", "Cy")
	if err != nil {
		t.Fatalf("NewBill: %v", err)
	}
	bill.AddShared(1800)
	if err := bill.AddFor("Ana", 1200); err != nil {
		t.Fatalf("AddFor(Ana): %v", err)
	}
	if err := bill.AddFor("Ben", 1500); err != nil {
		t.Fatalf("AddFor(Ben): %v", err)
	}
	if err := bill.AddFor("Cy", 900); err != nil {
		t.Fatalf("AddFor(Cy): %v", err)
	}
	want := map[string]int{"Ana": 1980, "Ben": 2310, "Cy": 1650}
	if got := bill.Shares(); !maps.Equal(got, want) {
		t.Errorf("Shares = %v, want %v", got, want)
	}
}

func TestTotalIsEveryonesShareAddedUp(t *testing.T) {
	bill, err := splitter.NewBill(10, "Ana", "Ben", "Cy")
	if err != nil {
		t.Fatalf("NewBill: %v", err)
	}
	bill.AddShared(1800)
	if err := bill.AddFor("Ana", 1200); err != nil {
		t.Fatalf("AddFor(Ana): %v", err)
	}
	if err := bill.AddFor("Ben", 1500); err != nil {
		t.Fatalf("AddFor(Ben): %v", err)
	}
	if err := bill.AddFor("Cy", 900); err != nil {
		t.Fatalf("AddFor(Cy): %v", err)
	}
	if got := bill.Total(); got != 5940 {
		t.Errorf("Total = %d, want 5940", got)
	}
}

func TestRefusesADishForSomeoneNotAtTheTable(t *testing.T) {
	bill, err := splitter.NewBill(10, "Ana", "Ben", "Cy")
	if err != nil {
		t.Fatalf("NewBill: %v", err)
	}
	if err := bill.AddFor("Dee", 800); err == nil {
		t.Error("AddFor(Dee) succeeded, want an error")
	}
}

func TestRefusesNegativeService(t *testing.T) {
	if _, err := splitter.NewBill(-1, "Ana", "Ben", "Cy"); err == nil {
		t.Error("NewBill(-1) succeeded, want an error")
	}
}

func TestRefusesServiceOverTwentyPercent(t *testing.T) {
	if _, err := splitter.NewBill(21, "Ana", "Ben", "Cy"); err == nil {
		t.Error("NewBill(21) succeeded, want an error")
	}
}

func TestRefusesABillWithNobodyAtTheTable(t *testing.T) {
	if _, err := splitter.NewBill(10); err == nil {
		t.Error("NewBill with no diners succeeded, want an error")
	}
}
