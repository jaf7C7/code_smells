package bins_test

import (
	"slices"
	"testing"
	"time"

	bins "bin_collections"
)

const schedule = `
Elm Road,general,2026-01-05,1
Elm Road,recycling,2026-01-06,2
Oak Lane,garden,2026-01-07,2
`

func day(month time.Month, d int) time.Time {
	return time.Date(2026, month, d, 0, 0, 0, 0, time.UTC)
}

func mustPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", what)
		}
	}()
	f()
}

func TestParsesARound(t *testing.T) {
	got := bins.ParseRound("Elm Road,recycling,2026-01-06,2")
	want := bins.Round{Street: "Elm Road", Bin: "recycling", First: day(time.January, 6), EveryWeeks: 2}
	if got != want {
		t.Errorf("ParseRound = %+v, want %+v", got, want)
	}
}

func TestScheduleSkipsBlankLines(t *testing.T) {
	if got := bins.ParseSchedule(schedule); len(got) != 3 {
		t.Errorf("ParseSchedule found %d rounds, want 3", len(got))
	}
}

func TestNextCollectionOnTheDayIsToday(t *testing.T) {
	r := bins.ParseRound("Elm Road,recycling,2026-01-06,2")
	if got, want := r.Next(day(time.January, 20)), day(time.January, 20); !got.Equal(want) {
		t.Errorf("Next = %v, want %v", got, want)
	}
}

func TestNextCollectionBetweenCollections(t *testing.T) {
	r := bins.ParseRound("Elm Road,recycling,2026-01-06,2")
	if got, want := r.Next(day(time.January, 21)), day(time.February, 3); !got.Equal(want) {
		t.Errorf("Next = %v, want %v", got, want)
	}
}

func TestNextCollectionBeforeTheFirstIsTheFirst(t *testing.T) {
	r := bins.ParseRound("Elm Road,recycling,2026-01-06,2")
	if got, want := r.Next(day(time.January, 1)), day(time.January, 6); !got.Equal(want) {
		t.Errorf("Next = %v, want %v", got, want)
	}
}

func TestUpcomingListsEveryBinForTheStreet(t *testing.T) {
	got := bins.Upcoming(bins.ParseSchedule(schedule), "elm road", day(time.January, 8))
	if want := []string{"general: Mon 12 Jan", "recycling: Tue 20 Jan"}; !slices.Equal(got, want) {
		t.Errorf("Upcoming = %q, want %q", got, want)
	}
}

func TestRejectsAnUnknownBin(t *testing.T) {
	mustPanic(t, "ParseRound with a compost bin", func() {
		bins.ParseRound("Elm Road,compost,2026-01-06,2")
	})
}

func TestRejectsABadDate(t *testing.T) {
	mustPanic(t, "ParseRound with 6/1/2026", func() {
		bins.ParseRound("Elm Road,general,6/1/2026,1")
	})
}

func TestRejectsZeroWeeks(t *testing.T) {
	mustPanic(t, "ParseRound every 0 weeks", func() {
		bins.ParseRound("Elm Road,general,2026-01-05,0")
	})
}

func TestUnknownStreetHasNoRounds(t *testing.T) {
	mustPanic(t, "Upcoming for Ash Close", func() {
		bins.Upcoming(bins.ParseSchedule(schedule), "Ash Close", day(time.January, 8))
	})
}
