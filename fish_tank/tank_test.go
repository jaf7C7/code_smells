package tank_test

import (
	"slices"
	"testing"

	tank "fish_tank"
)

var (
	tropicalTemp = tank.Range{Low: 24, High: 27}
	neutralPH    = tank.Range{Low: 6.5, High: 7.5}
)

func TestLatestIsTheMostRecentReading(t *testing.T) {
	aquarium := tank.NewAquarium()
	aquarium.Record(tank.Reading{TempC: 25, PH: 7.0})
	aquarium.Record(tank.Reading{TempC: 26, PH: 7.2})
	got, ok := aquarium.Latest()
	if want := (tank.Reading{TempC: 26, PH: 7.2}); !ok || got != want {
		t.Errorf("Latest = %+v, %v, want %+v, true", got, ok, want)
	}
}

func TestNoLatestReadingBeforeAnythingIsRecorded(t *testing.T) {
	if _, ok := tank.NewAquarium().Latest(); ok {
		t.Error("Latest reported a reading for a new aquarium")
	}
}

func TestAverageTemperatureCoversEveryReading(t *testing.T) {
	aquarium := tank.NewAquarium()
	aquarium.Record(tank.Reading{TempC: 24, PH: 7.0})
	aquarium.Record(tank.Reading{TempC: 25, PH: 7.0})
	aquarium.Record(tank.Reading{TempC: 27, PH: 7.0})
	if got, want := aquarium.AverageTemp(), (24.0+25+27)/3; got != want {
		t.Errorf("AverageTemp = %v, want %v", got, want)
	}
}

func TestNoAlertsWhenTheWaterIsWithinRange(t *testing.T) {
	aquarium := tank.NewAquarium()
	aquarium.Record(tank.Reading{TempC: 27, PH: 6.5})
	if got := aquarium.Alerts(tropicalTemp, neutralPH); len(got) != 0 {
		t.Errorf("Alerts = %q, want none", got)
	}
}

func TestAlertsDescribeEachReadingOutOfRange(t *testing.T) {
	aquarium := tank.NewAquarium()
	aquarium.Record(tank.Reading{TempC: 22.5, PH: 7.8})
	got := aquarium.Alerts(tropicalTemp, neutralPH)
	want := []string{"temperature 22.5°C outside 24.0-27.0", "pH 7.8 outside 6.5-7.5"}
	if !slices.Equal(got, want) {
		t.Errorf("Alerts = %q, want %q", got, want)
	}
}

func TestAlertsOnlyLookAtTheLatestReading(t *testing.T) {
	aquarium := tank.NewAquarium()
	aquarium.Record(tank.Reading{TempC: 30, PH: 7.0})
	aquarium.Record(tank.Reading{TempC: 25, PH: 7.0})
	if got := aquarium.Alerts(tropicalTemp, neutralPH); len(got) != 0 {
		t.Errorf("Alerts = %q, want none", got)
	}
}
