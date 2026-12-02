package karting_test

import (
	"slices"
	"testing"
	"time"

	karting "go_karting"
)

func laps() []karting.Lap {
	return []karting.Lap{
		{Driver: "Ana", Time: 52 * time.Second},
		{Driver: "Raj", Time: 49 * time.Second},
		{Driver: "Lu", Time: 47 * time.Second},
		{Driver: "Ana", Time: 55 * time.Second},
	}
}

func drivers(laps []karting.Lap) []string {
	var drivers []string
	for _, lap := range laps {
		drivers = append(drivers, lap.Driver)
	}
	return drivers
}

func TestTrackTimeIsTheSumOfAllLaps(t *testing.T) {
	if got := karting.NewSession(laps()).TrackTime(); got != "3:23" {
		t.Errorf("TrackTime = %q, want 3:23", got)
	}
}

func TestTrackTimePadsSeconds(t *testing.T) {
	session := karting.NewSession([]karting.Lap{{Driver: "Ana", Time: 65 * time.Second}})
	if got := session.TrackTime(); got != "1:05" {
		t.Errorf("TrackTime = %q, want 1:05", got)
	}
}

func TestRecordedLapsCountTowardsTrackTime(t *testing.T) {
	session := karting.NewSession(laps())
	session.Record(karting.Lap{Driver: "Raj", Time: 37 * time.Second})
	if got := session.TrackTime(); got != "4:00" {
		t.Errorf("TrackTime = %q, want 4:00", got)
	}
}

func TestRecordedLapsAreListedInTheOrderDriven(t *testing.T) {
	session := karting.NewSession(laps())
	session.Record(karting.Lap{Driver: "Raj", Time: 37 * time.Second})
	got := drivers(session.Laps())
	if want := []string{"Ana", "Raj", "Lu", "Ana", "Raj"}; !slices.Equal(got, want) {
		t.Errorf("Laps = %v, want %v", got, want)
	}
}

func TestDisqualifyingADriverRemovesTheirLaps(t *testing.T) {
	session := karting.NewSession(laps())
	session.Disqualify("Ana")
	if got, want := drivers(session.Laps()), []string{"Raj", "Lu"}; !slices.Equal(got, want) {
		t.Errorf("Laps = %v, want %v", got, want)
	}
	if got := session.TrackTime(); got != "1:36" {
		t.Errorf("TrackTime = %q, want 1:36", got)
	}
}

func TestFastestListsLapsQuickestFirst(t *testing.T) {
	session := karting.NewSession(laps())
	var got []time.Duration
	for _, lap := range session.Fastest() {
		got = append(got, lap.Time)
	}
	want := []time.Duration{47 * time.Second, 49 * time.Second, 52 * time.Second, 55 * time.Second}
	if !slices.Equal(got, want) {
		t.Errorf("Fastest = %v, want %v", got, want)
	}
}
