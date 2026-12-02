package crossing_test

import (
	"slices"
	"testing"
	"time"

	crossing "traffic_lights"
)

var standard = crossing.Timings{
	Amber:     100 * time.Millisecond,
	Walk:      300 * time.Millisecond,
	Clearance: 200 * time.Millisecond,
}

func crossAndRecord(t *testing.T) []crossing.Signal {
	t.Helper()
	var shown []crossing.Signal
	c, err := crossing.New(standard, func(s crossing.Signal) { shown = append(shown, s) })
	if err != nil {
		t.Fatal(err)
	}
	c.Cross()
	return shown
}

func TestTrafficGetsAmberBeforeItHasToStop(t *testing.T) {
	shown := crossAndRecord(t)
	if want := (crossing.Signal{Traffic: "amber", Pedestrian: "red man"}); shown[0] != want {
		t.Errorf("first signal = %+v, want %+v", shown[0], want)
	}
}

func TestPedestriansGetTheGreenManWhileTrafficIsHeldOnRed(t *testing.T) {
	shown := crossAndRecord(t)
	if want := (crossing.Signal{Traffic: "red", Pedestrian: "green man"}); shown[1] != want {
		t.Errorf("second signal = %+v, want %+v", shown[1], want)
	}
}

func TestBothSidesFlashBeforeTrafficMovesAgain(t *testing.T) {
	shown := crossAndRecord(t)
	if want := (crossing.Signal{Traffic: "flashing amber", Pedestrian: "flashing green man"}); shown[2] != want {
		t.Errorf("third signal = %+v, want %+v", shown[2], want)
	}
}

func TestEndsWithTrafficMovingAndPedestriansWaiting(t *testing.T) {
	shown := crossAndRecord(t)
	want := []crossing.Signal{
		{Traffic: "amber", Pedestrian: "red man"},
		{Traffic: "red", Pedestrian: "green man"},
		{Traffic: "flashing amber", Pedestrian: "flashing green man"},
		{Traffic: "green", Pedestrian: "red man"},
	}
	if !slices.Equal(shown, want) {
		t.Errorf("signals = %+v, want %+v", shown, want)
	}
}

func TestACrossingTakesEveryPhaseInFull(t *testing.T) {
	start := time.Now()
	crossAndRecord(t)
	if elapsed, want := time.Since(start), standard.Amber+standard.Walk+standard.Clearance; elapsed < want {
		t.Errorf("crossing took %v, want at least %v", elapsed, want)
	}
}

func TestRefusesAPhaseWithNoDuration(t *testing.T) {
	timings := standard
	timings.Walk = 0
	if _, err := crossing.New(timings, func(crossing.Signal) {}); err == nil {
		t.Error("New accepted a zero walk time, want an error")
	}
}
