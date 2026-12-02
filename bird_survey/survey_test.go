package survey_test

import (
	"maps"
	"strings"
	"testing"
	"time"

	survey "bird_survey"
)

const records = `2026-04-11,blackbird,3
2026-04-11,wren,1

2026-04-12,blackbird,2
2026-04-12,robin,4
2026-04-12,wren,2
`

func parse(t *testing.T, text string) []survey.Sighting {
	t.Helper()
	sightings, err := survey.Parse(strings.NewReader(text))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return sightings
}

func TestParsesOneSightingPerLine(t *testing.T) {
	got := parse(t, "2026-04-11,blackbird,3\n")
	want := survey.Sighting{
		Date:    time.Date(2026, 4, 11, 0, 0, 0, 0, time.UTC),
		Species: "blackbird",
		Count:   3,
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("Parse = %+v, want [%+v]", got, want)
	}
}

func TestBlankLinesAreIgnored(t *testing.T) {
	if got := parse(t, records); len(got) != 5 {
		t.Errorf("Parse found %d sightings, want 5", len(got))
	}
}

func TestTotalsAddUpEachSpeciesAcrossDays(t *testing.T) {
	got := survey.Totals(parse(t, records))
	want := map[string]int{"blackbird": 5, "wren": 3, "robin": 4}
	if !maps.Equal(got, want) {
		t.Errorf("Totals = %v, want %v", got, want)
	}
}

func TestBusiestDayHasTheMostBirds(t *testing.T) {
	day, birds := survey.BusiestDay(parse(t, records))
	if want := time.Date(2026, 4, 12, 0, 0, 0, 0, time.UTC); !day.Equal(want) || birds != 8 {
		t.Errorf("BusiestDay = %v, %d, want %v, 8", day, birds, want)
	}
}
