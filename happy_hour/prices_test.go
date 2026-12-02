package bar_test

import (
	"testing"
	"time"

	bar "happy_hour"
)

var pint = bar.Drink{Name: "Pint of bitter", Pence: 480}

func wednesday(hour, minute int) time.Time {
	return time.Date(2026, 6, 3, hour, minute, 0, 0, time.UTC)
}

func saturday(hour, minute int) time.Time {
	return time.Date(2026, 6, 6, hour, minute, 0, 0, time.UTC)
}

func TestFullPriceBeforeHappyHour(t *testing.T) {
	defer bar.FixClock(wednesday(16, 59))()
	if got := bar.Price(pint); got != 480 {
		t.Errorf("Price = %d, want 480", got)
	}
}

func TestQuarterOffFromFiveOClock(t *testing.T) {
	defer bar.FixClock(wednesday(17, 0))()
	if got := bar.Price(pint); got != 360 {
		t.Errorf("Price = %d, want 360", got)
	}
}

func TestHappyHourEndsAtSeven(t *testing.T) {
	defer bar.FixClock(wednesday(19, 0))()
	if bar.IsHappyHour() {
		t.Error("IsHappyHour at 19:00 = true, want false")
	}
}

func TestNoHappyHourAtWeekends(t *testing.T) {
	defer bar.FixClock(saturday(18, 0))()
	if bar.IsHappyHour() {
		t.Error("IsHappyHour on Saturday = true, want false")
	}
}

func TestTabAddsUpTheDrinks(t *testing.T) {
	defer bar.FixClock(wednesday(18, 30))()
	cola := bar.Drink{Name: "Cola", Pence: 240}
	if got := bar.Tab([]bar.Drink{pint, cola}); got != 360+180 {
		t.Errorf("Tab = %d, want 540", got)
	}
}
