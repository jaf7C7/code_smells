package rink_test

import (
	"slices"
	"testing"
	"time"

	rink "ice_rink"
)

var opening = time.Date(2026, time.December, 12, 10, 0, 0, 0, time.UTC)

func newRink() *rink.Rink {
	return rink.New(30, 3, opening)
}

func TestHiringSkatesCostsThreeFiftyAPair(t *testing.T) {
	r := newRink()
	r.StockSkates(7, 2)
	for range 2 {
		if _, err := r.HireSkates(7); err != nil {
			t.Fatal(err)
		}
	}
	if got := r.HireTakings(); got != 2*350 {
		t.Errorf("HireTakings = %d, want %d", got, 2*350)
	}
}

func TestEachHireGetsItsOwnTicket(t *testing.T) {
	r := newRink()
	r.StockSkates(7, 2)
	first, err := r.HireSkates(7)
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.HireSkates(7)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Errorf("both hires got ticket %d", first)
	}
}

func TestCannotHireASizeThatHasRunOut(t *testing.T) {
	r := newRink()
	r.StockSkates(7, 1)
	if _, err := r.HireSkates(7); err != nil {
		t.Fatal(err)
	}
	if _, err := r.HireSkates(7); err == nil {
		t.Error("hiring from an empty shelf succeeded, want an error")
	}
}

func TestReturnedSkatesCanBeHiredAgain(t *testing.T) {
	r := newRink()
	r.StockSkates(7, 1)
	ticket, err := r.HireSkates(7)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ReturnSkates(ticket); err != nil {
		t.Fatal(err)
	}
	if _, err := r.HireSkates(7); err != nil {
		t.Errorf("hiring returned skates: %v, want no error", err)
	}
}

func TestCannotReturnSkatesOnAnUnknownTicket(t *testing.T) {
	r := newRink()
	if err := r.ReturnSkates(42); err == nil {
		t.Error("ReturnSkates(42) succeeded, want an error")
	}
}

func TestBookingASessionTakesPlacesAndNinePoundsEach(t *testing.T) {
	r := newRink()
	if err := r.BookSession("Saturday disco", 4); err != nil {
		t.Fatal(err)
	}
	if got := r.PlacesLeft("Saturday disco"); got != 30-4 {
		t.Errorf("PlacesLeft = %d, want %d", got, 30-4)
	}
	if got := r.SessionTakings(); got != 4*900 {
		t.Errorf("SessionTakings = %d, want %d", got, 4*900)
	}
}

func TestASessionCanBeBookedRightUpToCapacityButNoFurther(t *testing.T) {
	r := newRink()
	if err := r.BookSession("Saturday disco", 30); err != nil {
		t.Fatalf("booking every place: %v", err)
	}
	if err := r.BookSession("Saturday disco", 1); err == nil {
		t.Error("booking past capacity succeeded, want an error")
	}
}

func joinAll(t *testing.T, r *rink.Rink, coach string, pupils ...string) {
	t.Helper()
	for _, pupil := range pupils {
		if err := r.JoinLesson(coach, pupil); err != nil {
			t.Fatal(err)
		}
	}
}

func TestALessonListsItsPupilsInTheOrderTheyJoined(t *testing.T) {
	r := newRink()
	joinAll(t, r, "Coach Mai", "Wren", "Ines")
	if got, want := r.Pupils("Coach Mai"), []string{"Wren", "Ines"}; !slices.Equal(got, want) {
		t.Errorf("Pupils = %v, want %v", got, want)
	}
}

func TestCannotJoinAFullLesson(t *testing.T) {
	r := newRink()
	joinAll(t, r, "Coach Mai", "Ines", "Tomasz", "Wren")
	if err := r.JoinLesson("Coach Mai", "Zara"); err == nil {
		t.Error("joining a full lesson succeeded, want an error")
	}
}

func TestIceNeedsResurfacingNinetyMinutesAfterTheLastTime(t *testing.T) {
	r := newRink()
	if r.ResurfaceDue(opening.Add(89 * time.Minute)) {
		t.Error("due after 89 minutes, want not yet")
	}
	if !r.ResurfaceDue(opening.Add(90 * time.Minute)) {
		t.Error("not due after 90 minutes, want due")
	}
}

func TestResurfacingRestartsTheClock(t *testing.T) {
	r := newRink()
	r.Resurfaced(opening.Add(60 * time.Minute))
	if r.ResurfaceDue(opening.Add(120 * time.Minute)) {
		t.Error("due 60 minutes after resurfacing, want not yet")
	}
}
