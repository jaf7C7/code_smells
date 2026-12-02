package schedule_test

import (
	"testing"

	schedule "radio_schedule"
)

func breakfast() schedule.Show {
	return schedule.Show{Title: "Breakfast", StartHour: 6, StartMinute: 30, EndHour: 9, EndMinute: 0}
}

func TestLengthIsInMinutes(t *testing.T) {
	if got := breakfast().Length(); got != 150 {
		t.Errorf("Length = %d, want 150", got)
	}
}

func TestSlotShowsTimesWithLeadingZeros(t *testing.T) {
	if got, want := breakfast().Slot(), "06:30-09:00 Breakfast"; got != want {
		t.Errorf("Slot = %q, want %q", got, want)
	}
}

func TestAShowIsOnAirFromItsFirstMinute(t *testing.T) {
	if !breakfast().OnAirAt(6, 30) {
		t.Error("OnAirAt(06:30) = false, want true")
	}
}

func TestAShowIsOffAirWhenItEnds(t *testing.T) {
	if breakfast().OnAirAt(9, 0) {
		t.Error("OnAirAt(09:00) = true, want false")
	}
}

func TestAShowIsOffAirBeforeItStarts(t *testing.T) {
	if breakfast().OnAirAt(6, 29) {
		t.Error("OnAirAt(06:29) = true, want false")
	}
}

func TestOverlappingShowsClash(t *testing.T) {
	news := schedule.Show{Title: "News", StartHour: 8, StartMinute: 45, EndHour: 9, EndMinute: 15}
	if !schedule.Clash(breakfast(), news) {
		t.Error("Clash(Breakfast 06:30-09:00, News 08:45-09:15) = false, want true")
	}
}

func TestBackToBackShowsDoNotClashWhicheverComesFirst(t *testing.T) {
	mornings := schedule.Show{Title: "Mornings", StartHour: 9, StartMinute: 0, EndHour: 12, EndMinute: 0}
	if schedule.Clash(breakfast(), mornings) {
		t.Error("Clash(Breakfast 06:30-09:00, Mornings 09:00-12:00) = true, want false")
	}
	if schedule.Clash(mornings, breakfast()) {
		t.Error("Clash(Mornings 09:00-12:00, Breakfast 06:30-09:00) = true, want false")
	}
}
