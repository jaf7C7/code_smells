package hall_test

import (
	"slices"
	"testing"

	hall "village_hall"
)

func hallWithMainRoom() *hall.Hall {
	h := hall.New()
	h.AddRoom("main hall", 1800)
	return h
}

func TestHireCostsTheRoomRateForEachHour(t *testing.T) {
	h := hallWithMainRoom()
	fee, err := h.Hire(hall.Hiring{Room: "main hall", Hirer: "Yoga club", Day: "2026-07-04", StartHour: 10, Hours: 2})
	if err != nil || fee != 2*1800 {
		t.Errorf("Hire = %d, %v, want %d", fee, err, 2*1800)
	}
}

func TestCannotHireARoomThatDoesNotExist(t *testing.T) {
	h := hallWithMainRoom()
	if _, err := h.Hire(hall.Hiring{Room: "kitchen", Day: "2026-07-04", StartHour: 10, Hours: 1}); err == nil {
		t.Error("Hire(kitchen) succeeded, want an error")
	}
}

func TestCannotHireARoomThatIsAlreadyHired(t *testing.T) {
	h := hallWithMainRoom()
	if _, err := h.Hire(hall.Hiring{Room: "main hall", Hirer: "Yoga club", Day: "2026-07-04", StartHour: 10, Hours: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Hire(hall.Hiring{Room: "main hall", Hirer: "Choir", Day: "2026-07-04", StartHour: 11, Hours: 2}); err == nil {
		t.Error("overlapping hire succeeded, want an error")
	}
}

func TestBackToBackHiresDoNotClash(t *testing.T) {
	h := hallWithMainRoom()
	if _, err := h.Hire(hall.Hiring{Room: "main hall", Hirer: "Yoga club", Day: "2026-07-04", StartHour: 10, Hours: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Hire(hall.Hiring{Room: "main hall", Hirer: "Choir", Day: "2026-07-04", StartHour: 12, Hours: 2}); err != nil {
		t.Errorf("back-to-back hire: %v, want no error", err)
	}
}

func TestListsTheHiringsOnADay(t *testing.T) {
	h := hallWithMainRoom()
	yoga := hall.Hiring{Room: "main hall", Hirer: "Yoga club", Day: "2026-07-04", StartHour: 10, Hours: 2}
	choir := hall.Hiring{Room: "main hall", Hirer: "Choir", Day: "2026-07-05", StartHour: 10, Hours: 2}
	for _, hiring := range []hall.Hiring{yoga, choir} {
		if _, err := h.Hire(hiring); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := h.HiringsOn("2026-07-05"), []hall.Hiring{choir}; !slices.Equal(got, want) {
		t.Errorf("HiringsOn = %v, want %v", got, want)
	}
}

func TestEachDrinkServedAddsItsPriceToTheTakings(t *testing.T) {
	h := hall.New()
	h.StockBar("bitter", 40, 400)
	h.StockBar("cider", 20, 450)
	for _, drink := range []string{"bitter", "bitter", "cider"} {
		if err := h.Serve(drink); err != nil {
			t.Fatal(err)
		}
	}
	if got := h.BarTakings(); got != 400+400+450 {
		t.Errorf("BarTakings = %d, want %d", got, 400+400+450)
	}
}

func TestTheBarCannotServeWhatItHasRunOutOf(t *testing.T) {
	h := hall.New()
	h.StockBar("cider", 1, 450)
	if err := h.Serve("cider"); err != nil {
		t.Fatal(err)
	}
	if err := h.Serve("cider"); err == nil {
		t.Error("serving from an empty barrel succeeded, want an error")
	}
}

func TestRecordsWhoHasEachKey(t *testing.T) {
	h := hall.New()
	if err := h.IssueKey(3, "Mrs Adeyemi"); err != nil {
		t.Fatal(err)
	}
	if holder, out := h.KeyHolder(3); !out || holder != "Mrs Adeyemi" {
		t.Errorf("KeyHolder(3) = %q, %v, want Mrs Adeyemi, true", holder, out)
	}
}

func TestAKeyCannotBeIssuedTwice(t *testing.T) {
	h := hall.New()
	if err := h.IssueKey(3, "Mrs Adeyemi"); err != nil {
		t.Fatal(err)
	}
	if err := h.IssueKey(3, "Mr Novak"); err == nil {
		t.Error("issuing a key that is out succeeded, want an error")
	}
}

func TestAReturnedKeyCanBeIssuedAgain(t *testing.T) {
	h := hall.New()
	if err := h.IssueKey(3, "Mrs Adeyemi"); err != nil {
		t.Fatal(err)
	}
	h.ReturnKey(3)
	if err := h.IssueKey(3, "Mr Novak"); err != nil {
		t.Errorf("issuing a returned key: %v, want no error", err)
	}
}

func TestRepairsStayOutstandingUntilMarkedDone(t *testing.T) {
	h := hall.New()
	h.ReportRepair("dripping tap", "Choir")
	boiler := h.ReportRepair("boiler", "Yoga club")
	h.ReportRepair("loose stair rod", "Mrs Adeyemi")
	if err := h.MarkRepaired(boiler); err != nil {
		t.Fatal(err)
	}
	if got, want := h.OutstandingRepairs(), []string{"dripping tap", "loose stair rod"}; !slices.Equal(got, want) {
		t.Errorf("OutstandingRepairs = %v, want %v", got, want)
	}
}

func TestCannotMarkAnUnknownRepairDone(t *testing.T) {
	h := hall.New()
	h.ReportRepair("dripping tap", "Choir")
	if err := h.MarkRepaired(2); err == nil {
		t.Error("MarkRepaired(2) of 1 succeeded, want an error")
	}
}
