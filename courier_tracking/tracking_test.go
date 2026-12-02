package tracking_test

import (
	"testing"
	"time"

	tracking "courier_tracking"
)

func march(day, hour int) time.Time {
	return time.Date(2026, 3, day, hour, 0, 0, 0, time.UTC)
}

func TestStandardParcelsArriveTwoWorkingDaysAfterDispatch(t *testing.T) {
	got := tracking.ExpectedDelivery(tracking.Parcel{ID: "P1", Dispatched: march(9, 10)})
	if want := march(11, 0); !got.Equal(want) {
		t.Errorf("ExpectedDelivery = %v, want %v", got, want)
	}
}

func TestExpressParcelsArriveTheNextWorkingDay(t *testing.T) {
	got := tracking.ExpectedDelivery(tracking.Parcel{ID: "P2", Dispatched: march(9, 10), Express: true})
	if want := march(10, 0); !got.Equal(want) {
		t.Errorf("ExpectedDelivery = %v, want %v", got, want)
	}
}

func TestParcelsDispatchedAfterTwoOClockTakeAnExtraDay(t *testing.T) {
	got := tracking.ExpectedDelivery(tracking.Parcel{ID: "P3", Dispatched: march(9, 14)})
	if want := march(12, 0); !got.Equal(want) {
		t.Errorf("ExpectedDelivery = %v, want %v", got, want)
	}
}

func TestWeekendsAreNotWorkingDays(t *testing.T) {
	got := tracking.ExpectedDelivery(tracking.Parcel{ID: "P4", Dispatched: march(6, 10)})
	if want := march(10, 0); !got.Equal(want) {
		t.Errorf("ExpectedDelivery = %v, want %v", got, want)
	}
}

func TestStatusForAParcelDueToday(t *testing.T) {
	got := tracking.Status(tracking.Parcel{ID: "P5", Dispatched: march(6, 10)})
	if want := "Out for delivery today"; got != want {
		t.Errorf("Status = %q, want %q", got, want)
	}
}

func TestStatusForAParcelDueTomorrow(t *testing.T) {
	got := tracking.Status(tracking.Parcel{ID: "P6", Dispatched: march(9, 10)})
	if want := "Arriving tomorrow"; got != want {
		t.Errorf("Status = %q, want %q", got, want)
	}
}

func TestStatusForAParcelDueLater(t *testing.T) {
	got := tracking.Status(tracking.Parcel{ID: "P7", Dispatched: march(10, 8)})
	if want := "Arriving Thursday 12 March"; got != want {
		t.Errorf("Status = %q, want %q", got, want)
	}
}

func TestStatusForALateParcel(t *testing.T) {
	got := tracking.Status(tracking.Parcel{ID: "P8", Dispatched: march(5, 10)})
	if want := "Delayed: sorry, your parcel is running late"; got != want {
		t.Errorf("Status = %q, want %q", got, want)
	}
}
