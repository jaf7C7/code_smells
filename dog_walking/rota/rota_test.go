package rota_test

import (
	"slices"
	"testing"
	"time"

	"dog_walking/rota"
)

func at(day, hour int) time.Time {
	return time.Date(2026, 3, day, hour, 0, 0, 0, time.UTC)
}

func TestWeekListsThatWeeksWalksInTimeOrder(t *testing.T) {
	walks := []rota.Walk{
		{Dog: "Rex", Walker: "Sam Jones", When: at(11, 9)},
		{Dog: "Bramble", Walker: "Ana Lima", When: at(9, 0)},
		{Dog: "Rex", Walker: "Ana Lima", When: at(16, 9)},
		{Dog: "Pip", Walker: "Sam Jones", When: at(15, 10)},
		{Dog: "Pip", Walker: "Sam Jones", When: at(8, 10)},
	}
	got := rota.Week(walks, at(12, 0))
	want := []string{"Mon 00:00 Bramble (AL)", "Wed 09:00 Rex (SJ)", "Sun 10:00 Pip (SJ)"}
	if !slices.Equal(got, want) {
		t.Errorf("Week = %q, want %q", got, want)
	}
}
