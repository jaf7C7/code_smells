package taxi_test

import (
	"fmt"
	"testing"
	"time"

	taxi "taxi_fares"
)

func at(hour, minute int) time.Time {
	return time.Date(2026, 6, 3, hour, minute, 0, 0, time.UTC)
}

func TestShortDaytimeJourneyCostsJustTheFlagFall(t *testing.T) {
	if got := taxi.Fare(taxi.Journey{Metres: 1000, Start: at(14, 0)}); got != 350 {
		t.Errorf("Fare = %d, want 350", got)
	}
}

func TestChargesForEachStretchStartedAfterTheFirstKilometre(t *testing.T) {
	cases := []struct {
		metres int
		want   int
	}{
		{1001, 350 + 20},
		{1200, 350 + 20},
		{1201, 350 + 2*20},
		{1450, 350 + 3*20},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%d metres", c.metres), func(t *testing.T) {
			if got := taxi.Fare(taxi.Journey{Metres: c.metres, Start: at(14, 0)}); got != c.want {
				t.Errorf("Fare = %d, want %d", got, c.want)
			}
		})
	}
}

func TestChargesForEachWholeHalfMinuteWaiting(t *testing.T) {
	j := taxi.Journey{Metres: 800, Waiting: 95 * time.Second, Start: at(14, 0)}
	if got := taxi.Fare(j); got != 350+3*20 {
		t.Errorf("Fare = %d, want %d", got, 350+3*20)
	}
}

func TestNightJourneysCostHalfAsMuchAgain(t *testing.T) {
	j := taxi.Journey{Metres: 1450, Waiting: 60 * time.Second, Start: at(23, 0)}
	if got := taxi.Fare(j); got != (350+3*20+2*20)*3/2 {
		t.Errorf("Fare = %d, want %d", got, (350+3*20+2*20)*3/2)
	}
}

func TestNightRateRunsFromTenAtNightToSixInTheMorning(t *testing.T) {
	cases := []struct {
		start time.Time
		want  int
	}{
		{at(21, 59), 350},
		{at(22, 0), 525},
		{at(5, 59), 525},
		{at(6, 0), 350},
	}
	for _, c := range cases {
		t.Run(c.start.Format("15:04"), func(t *testing.T) {
			if got := taxi.Fare(taxi.Journey{Metres: 800, Start: c.start}); got != c.want {
				t.Errorf("Fare = %d, want %d", got, c.want)
			}
		})
	}
}

func TestQuotesDayAndNightFaresForADistance(t *testing.T) {
	day, night := taxi.Quote(1450)
	if day != 410 || night != 615 {
		t.Errorf("Quote(1450) = %d, %d, want 410, 615", day, night)
	}
}
