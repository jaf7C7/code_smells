package shoes_test

import (
	"testing"

	shoes "shoe_shop"
)

func shopWith(t *testing.T, stock ...shoes.Shoe) *shoes.Shop {
	t.Helper()
	shop := &shoes.Shop{}
	for _, shoe := range stock {
		if err := shop.Add(shoe.Model, shoe.Size, shoe.Pairs); err != nil {
			t.Fatal(err)
		}
	}
	return shop
}

func pairsInStock(t *testing.T, shop *shoes.Shop, model, size string) int {
	t.Helper()
	pairs, err := shop.PairsInStock(model, size)
	if err != nil {
		t.Fatal(err)
	}
	return pairs
}

func TestLabelShowsUKAndEuropeanSizes(t *testing.T) {
	got, err := shoes.Label("UK 9")
	if err != nil || got != "UK 9 / EU 43" {
		t.Errorf("Label(UK 9) = %q, %v, want \"UK 9 / EU 43\"", got, err)
	}
}

func TestLabelConvertsEuropeanSizes(t *testing.T) {
	got, err := shoes.Label("EU 40")
	if err != nil || got != "UK 6 / EU 40" {
		t.Errorf("Label(EU 40) = %q, %v, want \"UK 6 / EU 40\"", got, err)
	}
}

func TestLabelKeepsHalfSizes(t *testing.T) {
	got, err := shoes.Label("UK 7.5")
	if err != nil || got != "UK 7.5 / EU 41.5" {
		t.Errorf("Label(UK 7.5) = %q, %v, want \"UK 7.5 / EU 41.5\"", got, err)
	}
}

func TestRefusesStockWithAnUnknownSizingSystem(t *testing.T) {
	if err := (&shoes.Shop{}).Add("Trail Runner", "US 10", 2); err == nil {
		t.Error("Add(US 10) succeeded, want an error")
	}
}

func TestRefusesStockWithoutASizeNumber(t *testing.T) {
	if err := (&shoes.Shop{}).Add("Trail Runner", "UK nine", 2); err == nil {
		t.Error("Add(UK nine) succeeded, want an error")
	}
}

func TestCountsPairsOfAModelInTheWantedSize(t *testing.T) {
	shop := shopWith(t,
		shoes.Shoe{Model: "Trail Runner", Size: "UK 9", Pairs: 2},
		shoes.Shoe{Model: "Trail Runner", Size: "UK 10", Pairs: 5},
		shoes.Shoe{Model: "City Loafer", Size: "UK 9", Pairs: 4},
	)
	if got := pairsInStock(t, shop, "Trail Runner", "UK 9"); got != 2 {
		t.Errorf("PairsInStock = %d, want 2", got)
	}
}

func TestCountsStockRecordedInEitherSystem(t *testing.T) {
	shop := shopWith(t,
		shoes.Shoe{Model: "Trail Runner", Size: "UK 9", Pairs: 2},
		shoes.Shoe{Model: "Trail Runner", Size: "EU 43", Pairs: 3},
	)
	if got := pairsInStock(t, shop, "Trail Runner", "EU 43"); got != 5 {
		t.Errorf("PairsInStock = %d, want 5", got)
	}
}
