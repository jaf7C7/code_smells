package tyres_test

import (
	"testing"

	tyres "tyre_fitting"
)

var (
	budget  = tyres.Tyre{Size: "195/65R15", PricePence: 6000}
	premium = tyres.Tyre{Size: "225/45R17", PricePence: 11000}
)

func order(t *testing.T, reg string, ts ...tyres.Tyre) *tyres.Order {
	t.Helper()
	o, err := tyres.NewOrder(reg, ts)
	if err != nil {
		t.Fatalf("NewOrder(%q, %v): %v", reg, ts, err)
	}
	return o
}

func TestRejectsAnOrderWithNoRegistration(t *testing.T) {
	if _, err := tyres.NewOrder("  ", []tyres.Tyre{budget}); err == nil {
		t.Error("NewOrder with a blank registration succeeded, want an error")
	}
}

func TestRejectsAnOrderWithNoTyres(t *testing.T) {
	if _, err := tyres.NewOrder("AB12 CDE", nil); err == nil {
		t.Error("NewOrder with no tyres succeeded, want an error")
	}
}

func TestRejectsMoreThanFourTyres(t *testing.T) {
	five := []tyres.Tyre{budget, budget, budget, budget, budget}
	if _, err := tyres.NewOrder("AB12 CDE", five); err == nil {
		t.Error("NewOrder with five tyres succeeded, want an error")
	}
}

func TestRejectsATyreWithNoPrice(t *testing.T) {
	free := tyres.Tyre{Size: "195/65R15"}
	if _, err := tyres.NewOrder("AB12 CDE", []tyres.Tyre{free}); err == nil {
		t.Error("NewOrder with an unpriced tyre succeeded, want an error")
	}
}

func TestRejectsATyreWithNoSize(t *testing.T) {
	unsized := tyres.Tyre{PricePence: 6000}
	if _, err := tyres.NewOrder("AB12 CDE", []tyres.Tyre{unsized}); err == nil {
		t.Error("NewOrder with an unsized tyre succeeded, want an error")
	}
}

func TestEachTyreCostsItsPricePlusFittingAndDisposal(t *testing.T) {
	const fitting, disposal = 1500, 250
	o := order(t, "AB12 CDE", budget, premium)
	want := budget.PricePence + premium.PricePence + 2*(fitting+disposal)
	if got := o.Total(); got != want {
		t.Errorf("Total = %d, want %d", got, want)
	}
}

func TestBayTimeIsTenMinutesPlusFifteenPerTyre(t *testing.T) {
	if got := order(t, "AB12 CDE", budget).BayMinutes(); got != 25 {
		t.Errorf("one tyre: BayMinutes = %d, want 25", got)
	}
	if got := order(t, "AB12 CDE", budget, budget, budget, budget).BayMinutes(); got != 70 {
		t.Errorf("four tyres: BayMinutes = %d, want 70", got)
	}
}

func TestTicketShowsTheRegistrationTyreSizesAndBayTime(t *testing.T) {
	got := order(t, " ab12 cde", budget, premium).Ticket()
	if want := "AB12 CDE: 195/65R15, 225/45R17 (40 min)"; got != want {
		t.Errorf("Ticket = %q, want %q", got, want)
	}
}
