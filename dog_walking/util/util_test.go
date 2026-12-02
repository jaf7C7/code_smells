package util_test

import (
	"testing"
	"time"

	"dog_walking/util"
)

func TestFormatPence(t *testing.T) {
	if got := util.FormatPence(4550); got != "£45.50" {
		t.Errorf("FormatPence(4550) = %q, want £45.50", got)
	}
}

func TestPlural(t *testing.T) {
	if got := util.Plural(1, "walk"); got != "1 walk" {
		t.Errorf("Plural(1) = %q, want 1 walk", got)
	}
	if got := util.Plural(3, "walk"); got != "3 walks" {
		t.Errorf("Plural(3) = %q, want 3 walks", got)
	}
	if got := util.Plural(0, "walk"); got != "0 walks" {
		t.Errorf("Plural(0) = %q, want 0 walks", got)
	}
}

func TestWeekStartIsTheMondayBefore(t *testing.T) {
	sunday := time.Date(2026, 3, 15, 18, 30, 0, 0, time.UTC)
	if got, want := util.WeekStart(sunday), time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("WeekStart(Sun 15 Mar) = %v, want %v", got, want)
	}
}

func TestWeekStartOfAMondayIsThatMonday(t *testing.T) {
	monday := time.Date(2026, 3, 9, 8, 0, 0, 0, time.UTC)
	if got, want := util.WeekStart(monday), time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("WeekStart(Mon 9 Mar) = %v, want %v", got, want)
	}
}

func TestInitials(t *testing.T) {
	if got := util.Initials("sam de la cruz"); got != "SDLC" {
		t.Errorf("Initials = %q, want SDLC", got)
	}
}
