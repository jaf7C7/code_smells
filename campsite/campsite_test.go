package campsite_test

import (
	"errors"
	"slices"
	"testing"

	"campsite"
)

func book(t *testing.T, site *campsite.Campsite, b campsite.Booking) {
	t.Helper()
	if err := site.Book(b); err != nil {
		t.Fatal(err)
	}
}

func TestBookedPitchesAreNoLongerFree(t *testing.T) {
	site := campsite.New(4)
	book(t, site, campsite.Booking{Pitch: 2, Name: "Okafor", Nights: 3})
	if got, want := site.FreePitches(), []int{1, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("FreePitches = %v, want %v", got, want)
	}
}

func TestCannotBookAPitchTwice(t *testing.T) {
	site := campsite.New(4)
	book(t, site, campsite.Booking{Pitch: 2, Name: "Okafor", Nights: 3})
	err := site.Book(campsite.Booking{Pitch: 2, Name: "Lind", Nights: 1})
	if !errors.Is(err, campsite.ErrPitchTaken) {
		t.Errorf("second booking: err = %v, want ErrPitchTaken", err)
	}
}

func TestCannotBookAPitchThatDoesNotExist(t *testing.T) {
	site := campsite.New(4)
	if err := site.Book(campsite.Booking{Pitch: 5, Nights: 1}); err == nil {
		t.Error("Book(pitch 5 of 4) succeeded, want an error")
	}
	if err := site.Book(campsite.Booking{Pitch: 0, Nights: 1}); err == nil {
		t.Error("Book(pitch 0) succeeded, want an error")
	}
}

func TestAPitchCostsTwentyTwoPoundsANight(t *testing.T) {
	site := campsite.New(4)
	book(t, site, campsite.Booking{Pitch: 1, Name: "Okafor", Nights: 3})
	if bill, err := site.CheckOut(1); err != nil || bill != 3*2200 {
		t.Errorf("CheckOut = %d, %v, want %d", bill, err, 3*2200)
	}
}

func TestElectricHookupAddsFourFiftyANight(t *testing.T) {
	site := campsite.New(4)
	book(t, site, campsite.Booking{Pitch: 1, Name: "Okafor", Nights: 2, Electric: true})
	if bill, err := site.CheckOut(1); err != nil || bill != 2*(2200+450) {
		t.Errorf("CheckOut = %d, %v, want %d", bill, err, 2*(2200+450))
	}
}

func TestCheckingOutFreesThePitch(t *testing.T) {
	site := campsite.New(1)
	book(t, site, campsite.Booking{Pitch: 1, Name: "Okafor", Nights: 1})
	if _, err := site.CheckOut(1); err != nil {
		t.Fatal(err)
	}
	if got, want := site.FreePitches(), []int{1}; !slices.Equal(got, want) {
		t.Errorf("FreePitches = %v, want %v", got, want)
	}
}

func TestShopSalesAddToTakings(t *testing.T) {
	site := campsite.New(1)
	site.Restock("milk", 10, 120)
	if err := site.Sell("milk", 2); err != nil {
		t.Fatal(err)
	}
	if got := site.ShopTakings(); got != 240 {
		t.Errorf("ShopTakings = %d, want 240", got)
	}
}

func TestShopCannotSellMoreThanItHas(t *testing.T) {
	site := campsite.New(1)
	site.Restock("milk", 2, 120)
	if err := site.Sell("milk", 2); err != nil {
		t.Fatal(err)
	}
	if err := site.Sell("milk", 1); err == nil {
		t.Error("Sell(milk) with none left succeeded, want an error")
	}
}

func TestShowerTokensCostFiftyPenceEach(t *testing.T) {
	site := campsite.New(1)
	if got := site.BuyShowerTokens(3); got != 150 {
		t.Errorf("BuyShowerTokens(3) = %d, want 150", got)
	}
}

func TestEachShowerUsesUpAToken(t *testing.T) {
	site := campsite.New(1)
	site.BuyShowerTokens(1)
	if err := site.UseShowerToken(); err != nil {
		t.Fatal(err)
	}
	if err := site.UseShowerToken(); err == nil {
		t.Error("second shower on one token succeeded, want an error")
	}
}

func TestLostPropertyIsListedAlphabetically(t *testing.T) {
	site := campsite.New(1)
	site.HandIn("torch", "toilet block")
	site.HandIn("mallet", "pitch 3")
	if got, want := site.LostProperty(), []string{"mallet", "torch"}; !slices.Equal(got, want) {
		t.Errorf("LostProperty = %v, want %v", got, want)
	}
}

func TestClaimingAnItemSaysWhereItWasFoundAndRemovesIt(t *testing.T) {
	site := campsite.New(1)
	site.HandIn("torch", "toilet block")
	if foundAt, ok := site.Claim("torch"); !ok || foundAt != "toilet block" {
		t.Errorf("Claim = %q, %v, want toilet block, true", foundAt, ok)
	}
	if got := site.LostProperty(); len(got) != 0 {
		t.Errorf("LostProperty after claim = %v, want none", got)
	}
}
