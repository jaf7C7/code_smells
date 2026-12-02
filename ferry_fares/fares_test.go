package ferry_test

import (
	"testing"
	"time"

	ferry "ferry_fares"
)

var (
	wednesday = time.Date(2026, 6, 3, 9, 30, 0, 0, time.UTC)
	saturday  = time.Date(2026, 6, 6, 9, 30, 0, 0, time.UTC)
)

func TestFootPassengersPayPerPerson(t *testing.T) {
	got := ferry.FootPassengerFare(ferry.Crossing{Adults: 2, Children: 1, Departs: wednesday})
	if want := 2*850 + 425; got != want {
		t.Errorf("FootPassengerFare = %d, want %d", got, want)
	}
}

func TestFootPassengersPayAQuarterMoreAtWeekends(t *testing.T) {
	got := ferry.FootPassengerFare(ferry.Crossing{Adults: 2, Departs: saturday})
	if want := 1700 + 425; got != want {
		t.Errorf("FootPassengerFare = %d, want %d", got, want)
	}
}

func TestFootPassengerGroupsOfSixGetTenPercentOff(t *testing.T) {
	got := ferry.FootPassengerFare(ferry.Crossing{Adults: 4, Children: 2, Departs: wednesday})
	if want := 4250 - 425; got != want {
		t.Errorf("FootPassengerFare = %d, want %d", got, want)
	}
}

func TestVehiclesPayForTheCarPlusEachPerson(t *testing.T) {
	got := ferry.VehicleFare(ferry.Crossing{Adults: 2, Children: 1, Departs: wednesday})
	if want := 3200 + 2*600 + 300; got != want {
		t.Errorf("VehicleFare = %d, want %d", got, want)
	}
}

func TestVehiclesPayAQuarterMoreAtWeekends(t *testing.T) {
	got := ferry.VehicleFare(ferry.Crossing{Adults: 2, Departs: saturday})
	if want := 4400 + 1100; got != want {
		t.Errorf("VehicleFare = %d, want %d", got, want)
	}
}

func TestVehicleGroupsOfSixGetTenPercentOff(t *testing.T) {
	got := ferry.VehicleFare(ferry.Crossing{Adults: 4, Children: 2, Departs: wednesday})
	if want := 6200 - 620; got != want {
		t.Errorf("VehicleFare = %d, want %d", got, want)
	}
}
