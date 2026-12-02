package lets_test

import (
	"testing"
	"time"

	lets "holiday_lets"
)

var (
	london = time.FixedZone("BST", 1*60*60)
	paris  = time.FixedZone("CEST", 2*60*60)
)

func seaview() lets.Stay {
	return lets.Stay{
		Cottage: "Seaview",
		Guests:  4,
		Arrive:  time.Date(2026, 7, 3, 15, 0, 0, 0, time.UTC),
		Depart:  time.Date(2026, 7, 6, 9, 0, 0, 0, time.UTC),
	}
}

func TestConfirmsEachStayWithLocalTimes(t *testing.T) {
	got := lets.Confirmation(lets.Booking{Ref: "HL-204", Guest: "Ms Okafor", Stays: []lets.Stay{seaview()}}, london)
	want := "Booking HL-204 for Ms Okafor\n" +
		"Seaview (4 guests): check in from Fri 3 Jul 16:00, check out by Mon 6 Jul 10:00"
	if got != want {
		t.Errorf("Confirmation =\n%s\nwant\n%s", got, want)
	}
}

func TestShowsTimesInTheGuestsTimeZone(t *testing.T) {
	got := lets.Confirmation(lets.Booking{Ref: "HL-204", Guest: "Ms Okafor", Stays: []lets.Stay{seaview()}}, paris)
	want := "Booking HL-204 for Ms Okafor\n" +
		"Seaview (4 guests): check in from Fri 3 Jul 17:00, check out by Mon 6 Jul 11:00"
	if got != want {
		t.Errorf("Confirmation =\n%s\nwant\n%s", got, want)
	}
}

func TestASingleGuestIsNotPlural(t *testing.T) {
	stay := seaview()
	stay.Guests = 1
	got := lets.Confirmation(lets.Booking{Ref: "HL-205", Guest: "Mr Lund", Stays: []lets.Stay{stay}}, london)
	want := "Booking HL-205 for Mr Lund\n" +
		"Seaview (1 guest): check in from Fri 3 Jul 16:00, check out by Mon 6 Jul 10:00"
	if got != want {
		t.Errorf("Confirmation =\n%s\nwant\n%s", got, want)
	}
}

func TestLeavesOutCancelledStays(t *testing.T) {
	cancelled := seaview()
	cancelled.Cottage = "Old Mill"
	cancelled.Cancelled = true
	got := lets.Confirmation(lets.Booking{Ref: "HL-206", Guest: "Ms Okafor", Stays: []lets.Stay{cancelled, seaview()}}, london)
	want := "Booking HL-206 for Ms Okafor\n" +
		"Seaview (4 guests): check in from Fri 3 Jul 16:00, check out by Mon 6 Jul 10:00"
	if got != want {
		t.Errorf("Confirmation =\n%s\nwant\n%s", got, want)
	}
}
