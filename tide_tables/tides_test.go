package tides_test

import (
	"reflect"
	"slices"
	"testing"

	tides "tide_tables"
)

func TestHighWatersAreTheHoursHigherThanBothNeighbours(t *testing.T) {
	got := tides.Pk([]float64{1.0, 3.0, 2.0, 4.0, 1.0})
	if want := []int{1, 3}; !slices.Equal(got, want) {
		t.Errorf("Pk = %v, want %v", got, want)
	}
}

func TestLevelHighWaterIsReportedAtItsFirstHour(t *testing.T) {
	got := tides.Pk([]float64{1.0, 3.0, 3.0, 1.0})
	if want := []int{1}; !slices.Equal(got, want) {
		t.Errorf("Pk = %v, want %v", got, want)
	}
}

func TestFirstAndLastHoursAreNeverHighWater(t *testing.T) {
	got := tides.Pk([]float64{5.0, 1.0, 5.0})
	if len(got) != 0 {
		t.Errorf("Pk = %v, want none", got)
	}
}

func TestWindowsAreRunsOfHoursDeepEnoughForDraughtPlusClearance(t *testing.T) {
	heights := []float64{0.5, 1.6, 2.0, 1.5, 0.4, 1.7}
	got := tides.Ok(heights, 1.0, 0.5)
	want := []tides.Win{{1, 3}, {5, 5}}
	if !slices.Equal(got, want) {
		t.Errorf("Ok = %v, want %v", got, want)
	}
}

func TestNoWindowWhenTheWaterIsNeverDeepEnough(t *testing.T) {
	got := tides.Ok([]float64{0.5, 1.0, 0.5}, 1.0, 0.5)
	if len(got) != 0 {
		t.Errorf("Ok = %v, want none", got)
	}
}

func TestReportsHighWatersAndWindowsTogether(t *testing.T) {
	heights := []float64{0.5, 1.6, 2.0, 1.5, 0.4, 1.7, 1.2}
	got := tides.Do(heights, 1.0, 0.5)
	want := tides.Res{P: []int{2, 5}, W: []tides.Win{{1, 3}, {5, 5}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Do = %+v, want %+v", got, want)
	}
}
