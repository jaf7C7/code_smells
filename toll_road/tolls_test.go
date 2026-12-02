package tolls_test

import (
	"testing"
	"time"

	tolls "toll_road"
)

func fixture() (map[string]tolls.Tariff, []tolls.Crossing) {
	tariffs := map[string]tolls.Tariff{
		"north": {
			Base:          map[tolls.Class]int{tolls.Car: 280, tolls.Van: 420, tolls.Lorry: 960},
			PeakExtraPct:  25,
			PeakStartHour: 7,
			PeakEndHour:   10,
		},
		"south": {
			Base:          map[tolls.Class]int{tolls.Car: 300, tolls.Van: 450, tolls.Lorry: 1100},
			PeakExtraPct:  50,
			PeakStartHour: 16,
			PeakEndHour:   19,
		},
	}
	crossings := []tolls.Crossing{
		{Plate: "KX21 ABC", Class: tolls.Car, At: time.Date(2026, 3, 2, 8, 15, 0, 0, time.UTC), Electric: false, Lane: 3, Axles: 2},
		{Plate: "BD70 XYZ", Class: tolls.Lorry, At: time.Date(2026, 3, 2, 11, 40, 0, 0, time.UTC), Electric: false, Lane: 1, Axles: 5},
		{Plate: "YT19 PQR", Class: tolls.Van, At: time.Date(2026, 3, 2, 17, 5, 0, 0, time.UTC), Electric: true, Lane: 2, Axles: 2},
		{Plate: "MC05 MOT", Class: tolls.Motorbike, At: time.Date(2026, 3, 3, 8, 30, 0, 0, time.UTC), Electric: false, Lane: 4, Axles: 2},
		{Plate: "EV23 VOL", Class: tolls.Car, At: time.Date(2026, 3, 3, 6, 59, 0, 0, time.UTC), Electric: true, Lane: 3, Axles: 2},
	}
	return tariffs, crossings
}

func TestCharge1(t *testing.T) {
	tariffs, crossings := fixture()
	if got := tariffs["north"].Charge(crossings[0]); got != 350 {
		t.Errorf("got %d, want 350", got)
	}
}

func TestCharge2(t *testing.T) {
	tariffs, crossings := fixture()
	if got := tariffs["south"].Charge(crossings[1]); got != 1100 {
		t.Errorf("got %d, want 1100", got)
	}
}

func TestCharge3(t *testing.T) {
	tariffs, crossings := fixture()
	if got := tariffs["south"].Charge(crossings[2]); got != 337 {
		t.Errorf("got %d, want 337", got)
	}
}

func TestCharge4(t *testing.T) {
	tariffs, crossings := fixture()
	if got := tariffs["north"].Charge(crossings[3]); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}

func TestCharge5(t *testing.T) {
	tariffs, crossings := fixture()
	if got := tariffs["north"].Charge(crossings[4]); got != 140 {
		t.Errorf("got %d, want 140", got)
	}
}
