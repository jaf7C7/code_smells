package bakesale_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	bakesale "cake_sale"
)

func record(t *testing.T, sale *bakesale.Sale, stall string, pence int) {
	t.Helper()
	if err := sale.Record(stall, pence); err != nil {
		t.Fatal(err)
	}
}

func TestRecordsTakingsForEachStall(t *testing.T) {
	sale := bakesale.NewSale()
	record(t, sale, "brownies", 450)
	record(t, sale, "flapjacks", 300)
	record(t, sale, "scones", 250)
	record(t, sale, "cupcakes", 600)
	record(t, sale, "fudge", 120)
	record(t, sale, "lemon drizzle", 375)
	record(t, sale, "shortbread", 220)
	record(t, sale, "rocky road", 510)

	var got []string
	for stall, pence := range sale.Takings() {
		got = append(got, fmt.Sprintf("%s=%d", stall, pence))
	}

	want := []string{
		"brownies=450", "flapjacks=300", "scones=250", "cupcakes=600",
		"fudge=120", "lemon drizzle=375", "shortbread=220", "rocky road=510",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Takings = %v, want %v", got, want)
	}
}

func TestSalesAtTheSameStallAddUp(t *testing.T) {
	sale := bakesale.NewSale()
	record(t, sale, "scones", 250)
	record(t, sale, "scones", 125)
	if got, want := sale.Takings(), map[string]int{"scones": 375}; !maps.Equal(got, want) {
		t.Errorf("Takings = %v, want %v", got, want)
	}
}

func TestRefusesSalesThatAreNotPositive(t *testing.T) {
	sale := bakesale.NewSale()
	if err := sale.Record("scones", 0); err == nil {
		t.Error("Record(scones, 0) succeeded, want an error")
	}
}

func TestChangingTheReportedTakingsDoesNotChangeTheSale(t *testing.T) {
	sale := bakesale.NewSale()
	record(t, sale, "fudge", 120)
	sale.Takings()["fudge"] = 0
	if got := sale.Takings()["fudge"]; got != 120 {
		t.Errorf("fudge takings = %d, want 120", got)
	}
}

func TestTotalIsTheSumOfAllStalls(t *testing.T) {
	sale := bakesale.NewSale()
	record(t, sale, "brownies", 450)
	record(t, sale, "fudge", 120)
	if got := sale.Total(); got != 570 {
		t.Errorf("Total = %d, want 570", got)
	}
}

func TestTopStallsAreTheBiggestEarnersWithTiesInNameOrder(t *testing.T) {
	sale := bakesale.NewSale()
	record(t, sale, "scones", 250)
	record(t, sale, "tiffin", 300)
	record(t, sale, "brownies", 300)
	record(t, sale, "fudge", 120)
	got := sale.TopStalls(3)
	if want := []string{"brownies", "tiffin", "scones"}; !slices.Equal(got, want) {
		t.Errorf("TopStalls(3) = %v, want %v", got, want)
	}
}

func TestTopStallsCopesWithFewerStallsThanAskedFor(t *testing.T) {
	sale := bakesale.NewSale()
	record(t, sale, "fudge", 120)
	if got, want := sale.TopStalls(3), []string{"fudge"}; !slices.Equal(got, want) {
		t.Errorf("TopStalls(3) = %v, want %v", got, want)
	}
}

func TestFormatsPenceAsPounds(t *testing.T) {
	if got := bakesale.FormatPence(1205); got != "£12.05" {
		t.Errorf("FormatPence(1205) = %q, want £12.05", got)
	}
}
