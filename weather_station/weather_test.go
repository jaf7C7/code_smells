package weather_test

import (
	"testing"

	weather "weather_station"
)

func TestBeaufortScale(t *testing.T) {
	if weather.Beaufort(0) != 0 {
		t.Error("failed")
	}
	if weather.Beaufort(1) != 1 {
		t.Error("failed")
	}
	if weather.Beaufort(11.9) != 2 {
		t.Error("failed")
	}
	if weather.Beaufort(12) != 3 {
		t.Error("failed")
	}
	if weather.Beaufort(49) != 6 {
		t.Error("failed")
	}
	if weather.Beaufort(62) != 8 {
		t.Error("failed")
	}
	if weather.Beaufort(120) != 8 {
		t.Error("failed")
	}
}

func TestSummary(t *testing.T) {
	s := weather.Summarise([]weather.Reading{
		{TempC: 11.0, WindKph: 8, RainMm: 0},
		{TempC: 14.5, WindKph: 15, RainMm: 0.5},
		{TempC: 9.0, WindKph: 22, RainMm: 4.0},
		{TempC: 12.2, WindKph: 5, RainMm: 0},
	})
	if s.Count != 4 {
		t.Error("wrong summary")
	}
	if s.MinTempC != 9.0 {
		t.Error("wrong summary")
	}
	if s.MaxTempC != 14.5 {
		t.Error("wrong summary")
	}
	if s.MeanTempC != 11.7 {
		t.Error("wrong summary")
	}
	if s.TotalRainMm != 4.5 {
		t.Error("wrong summary")
	}
	if s.WetHours != 2 {
		t.Error("wrong summary")
	}
}

func TestDescribe(t *testing.T) {
	if weather.Describe(weather.Reading{TempC: 12.5, WindKph: 15, RainMm: 0}) != "12.5°C, force 3, dry" {
		t.Error("bad description")
	}
	if weather.Describe(weather.Reading{TempC: 8, WindKph: 30, RainMm: 2}) != "8.0°C, force 5, rain 2.0mm" {
		t.Error("bad description")
	}
}
