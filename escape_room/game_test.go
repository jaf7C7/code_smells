package escape_test

import (
	"errors"
	"testing"
	"time"

	escape "escape_room"
)

func TestGame(t *testing.T) {
	game := escape.NewGame(map[string]string{
		"padlock":   "4721",
		"bookshelf": "moby dick",
		"painting":  "north",
	}, 2)
	if game.Solved() != 0 || game.Escaped() {
		t.Fatalf("new game: solved=%d escaped=%v, want 0, false", game.Solved(), game.Escaped())
	}

	ok, err := game.Solve("padlock", "1234")
	if ok || err != nil {
		t.Fatalf("Solve(padlock, 1234) = %v, %v, want false, nil", ok, err)
	}
	ok, err = game.Solve("padlock", "4721")
	if !ok || err != nil {
		t.Fatalf("Solve(padlock, 4721) = %v, %v, want true, nil", ok, err)
	}
	if game.Solved() != 1 {
		t.Fatalf("Solved = %d, want 1", game.Solved())
	}

	ok, _ = game.Solve("bookshelf", "  Moby Dick ")
	if !ok {
		t.Fatal("Solve(bookshelf, \"  Moby Dick \") = false, want true")
	}
	ok, _ = game.Solve("padlock", "4721")
	if !ok || game.Solved() != 2 {
		t.Fatalf("solving padlock again: ok=%v solved=%d, want true, 2", ok, game.Solved())
	}

	if _, err := game.Solve("trapdoor", "up"); err == nil {
		t.Fatal("Solve(trapdoor) succeeded, want an error")
	}

	if err := game.Hint(); err != nil {
		t.Fatalf("first Hint = %v, want nil", err)
	}
	if err := game.Hint(); err != nil {
		t.Fatalf("second Hint = %v, want nil", err)
	}
	if err := game.Hint(); !errors.Is(err, escape.ErrNoHintsLeft) {
		t.Fatalf("third Hint = %v, want ErrNoHintsLeft", err)
	}

	if game.Escaped() {
		t.Fatal("Escaped = true with one puzzle left")
	}
	if ok, _ := game.Solve("painting", "north"); !ok || !game.Escaped() {
		t.Fatal("Escaped = false with every puzzle solved")
	}
	if got := game.FinalTime(41 * time.Minute); got != 45*time.Minute {
		t.Fatalf("FinalTime(41m) = %v, want 45m", got)
	}
}
