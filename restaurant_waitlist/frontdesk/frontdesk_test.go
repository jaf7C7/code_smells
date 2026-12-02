package frontdesk_test

import (
	"testing"

	waitlist "restaurant_waitlist"
	"restaurant_waitlist/frontdesk"
)

func waiting(t *testing.T, parties ...waitlist.Party) *waitlist.Waitlist {
	t.Helper()
	w := waitlist.New(10)
	for _, p := range parties {
		if err := w.Join(p); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func TestBoardListsPartiesInOrder(t *testing.T) {
	w := waiting(t, waitlist.Party{Name: "Okafor", Size: 4}, waitlist.Party{Name: "Lind", Size: 2})
	if got, want := frontdesk.Board(w), "1. Okafor (4)\n2. Lind (2)\n"; got != want {
		t.Errorf("Board = %q, want %q", got, want)
	}
}

func TestAWalkoutLeavesTheWaitlist(t *testing.T) {
	w := waiting(t,
		waitlist.Party{Name: "Okafor", Size: 4},
		waitlist.Party{Name: "Lind", Size: 2},
		waitlist.Party{Name: "Patel", Size: 3},
	)
	if !frontdesk.Walkout(w, "Lind") {
		t.Fatal("Walkout(Lind) = false, want true")
	}
	if got, want := frontdesk.Board(w), "1. Okafor (4)\n2. Patel (3)\n"; got != want {
		t.Errorf("Board = %q, want %q", got, want)
	}
}

func TestAWalkoutForSomeoneNotWaitingChangesNothing(t *testing.T) {
	w := waiting(t, waitlist.Party{Name: "Okafor", Size: 4})
	if frontdesk.Walkout(w, "Lind") {
		t.Error("Walkout(Lind) = true, want false")
	}
	if got, want := frontdesk.Board(w), "1. Okafor (4)\n"; got != want {
		t.Errorf("Board = %q, want %q", got, want)
	}
}
