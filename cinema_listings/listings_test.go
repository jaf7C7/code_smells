package listings_test

import (
	"testing"
	"time"

	listings "cinema_listings"
)

func at(hour, minute int) time.Time {
	return time.Date(2026, 3, 14, hour, minute, 0, 0, time.UTC)
}

func eveningShowing() listings.Screening {
	return listings.Screening{Title: "The Lighthouse Keeper", Start: at(19, 30), Runtime: 110 * time.Minute}
}

func TestFilmStartsTwentyMinutesAfterTheAdvertisedTime(t *testing.T) {
	if got, want := eveningShowing().FilmStarts(), at(19, 50); !got.Equal(want) {
		t.Errorf("FilmStarts = %v, want %v", got, want)
	}
}

func TestFilmEndsOneRuntimeAfterItStarts(t *testing.T) {
	if got, want := eveningShowing().Ends(), at(21, 40); !got.Equal(want) {
		t.Errorf("Ends = %v, want %v", got, want)
	}
}

func TestScreenIsFreeFifteenMinutesAfterTheFilmEnds(t *testing.T) {
	if got, want := eveningShowing().ScreenFree(), at(21, 55); !got.Equal(want) {
		t.Errorf("ScreenFree = %v, want %v", got, want)
	}
}

func TestListingShowsAllTheTimes(t *testing.T) {
	want := "19:30 The Lighthouse Keeper (film starts 19:50, ends 21:40)"
	if got := eveningShowing().Listing(); got != want {
		t.Errorf("Listing = %q, want %q", got, want)
	}
}
