package waitlist_test

import (
	"testing"

	waitlist "restaurant_waitlist"
)

func join(t *testing.T, w *waitlist.Waitlist, name string, size int) {
	t.Helper()
	if err := w.Join(waitlist.Party{Name: name, Size: size}); err != nil {
		t.Fatal(err)
	}
}

func TestPartiesWaitInTheOrderTheyJoined(t *testing.T) {
	w := waitlist.New(10)
	join(t, w, "Okafor", 4)
	join(t, w, "Lind", 2)
	if got := w.Position("Lind"); got != 2 {
		t.Errorf("Position(Lind) = %d, want 2", got)
	}
}

func TestAPartyNotWaitingHasNoPosition(t *testing.T) {
	if got := waitlist.New(10).Position("Lind"); got != 0 {
		t.Errorf("Position(Lind) = %d, want 0", got)
	}
}

func TestPartiesOfOneToEightCanJoin(t *testing.T) {
	w := waitlist.New(10)
	if err := w.Join(waitlist.Party{Name: "Solo", Size: 1}); err != nil {
		t.Errorf("Join(1) = %v, want no error", err)
	}
	if err := w.Join(waitlist.Party{Name: "Big table", Size: 8}); err != nil {
		t.Errorf("Join(8) = %v, want no error", err)
	}
	if err := w.Join(waitlist.Party{Name: "Coach trip", Size: 9}); err == nil {
		t.Error("Join(9) succeeded, want an error")
	}
}

func TestCannotJoinAFullWaitlist(t *testing.T) {
	w := waitlist.New(1)
	join(t, w, "Okafor", 4)
	if err := w.Join(waitlist.Party{Name: "Lind", Size: 2}); err == nil {
		t.Error("Join to a full waitlist succeeded, want an error")
	}
}

func TestCannotJoinTwice(t *testing.T) {
	w := waitlist.New(10)
	join(t, w, "Okafor", 4)
	if err := w.Join(waitlist.Party{Name: "Okafor", Size: 4}); err == nil {
		t.Error("second Join for Okafor succeeded, want an error")
	}
}

func TestATableGoesToTheFirstPartyThatFits(t *testing.T) {
	w := waitlist.New(10)
	join(t, w, "Okafor", 4)
	join(t, w, "Lind", 2)
	join(t, w, "Patel", 2)
	got, ok := w.Seat(2)
	if !ok || got.Name != "Lind" {
		t.Errorf("Seat(2) = %v, %v, want Lind", got, ok)
	}
	if pos := w.Position("Patel"); pos != 2 {
		t.Errorf("Position(Patel) after seating Lind = %d, want 2", pos)
	}
}

func TestATableTooSmallForEveryoneSeatsNobody(t *testing.T) {
	w := waitlist.New(10)
	join(t, w, "Okafor", 4)
	if _, ok := w.Seat(3); ok {
		t.Error("Seat(3) seated someone, want nobody")
	}
}
