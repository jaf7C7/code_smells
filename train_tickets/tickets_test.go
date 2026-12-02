package tickets_test

import (
	"errors"
	"testing"

	tickets "train_tickets"
)

func reservations() *tickets.Reservations {
	return tickets.NewReservations(map[string]int{"07:12": 2, "07:42": 10, "08:12": 30})
}

func TestReservingTakesSeats(t *testing.T) {
	r := reservations()
	if err := r.Reserve("07:42", 4); err != nil {
		t.Fatal(err)
	}
	if got := r.SeatsLeft("07:42"); got != 6 {
		t.Errorf("SeatsLeft = %d, want 6", got)
	}
}

func TestCanTakeTheLastSeats(t *testing.T) {
	if err := reservations().Reserve("07:12", 2); err != nil {
		t.Errorf("Reserve(07:12, 2) = %v, want no error", err)
	}
}

func TestUpToSixSeatsCanBeBookedAtOnce(t *testing.T) {
	if err := reservations().Reserve("08:12", 6); err != nil {
		t.Errorf("Reserve(08:12, 6) = %v, want no error", err)
	}
}

func TestCannotTakeMoreSeatsThanAreLeft(t *testing.T) {
	if err := reservations().Reserve("07:12", 3); err == nil {
		t.Error("Reserve(07:12, 3) succeeded, want an error")
	}
}

func TestBooksTheFirstTrainWithRoom(t *testing.T) {
	r := reservations()
	got, err := tickets.BookFirstAvailable(r, []string{"07:12", "07:42", "08:12"}, 3)
	if err != nil || got != "07:42" {
		t.Errorf("BookFirstAvailable = %q, %v, want 07:42", got, err)
	}
	if left := r.SeatsLeft("07:12"); left != 2 {
		t.Errorf("SeatsLeft(07:12) = %d, want 2 (untouched)", left)
	}
}

func TestReportsWhenEveryTrainIsFull(t *testing.T) {
	_, err := tickets.BookFirstAvailable(reservations(), []string{"07:12"}, 3)
	if !errors.Is(err, tickets.ErrNoTrainHasRoom) {
		t.Errorf("BookFirstAvailable = %v, want ErrNoTrainHasRoom", err)
	}
}

func TestStopsAtATrainThatDoesNotExist(t *testing.T) {
	r := reservations()
	if _, err := tickets.BookFirstAvailable(r, []string{"06:55", "07:42"}, 1); err == nil {
		t.Error("BookFirstAvailable succeeded, want an error for the 06:55")
	}
	if left := r.SeatsLeft("07:42"); left != 10 {
		t.Errorf("SeatsLeft(07:42) = %d, want 10 (untouched)", left)
	}
}

func TestCustomerMessages(t *testing.T) {
	r := reservations()
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"booked", r.Reserve("08:12", 1), "Booked. Have a good journey!"},
		{"all full", tickets.ErrNoTrainHasRoom, "Sorry, every train you chose is full."},
		{"no such train", r.Reserve("06:55", 1), "We couldn't find that train. Please check the timetable."},
		{"too many seats", r.Reserve("08:12", 7), "For more than 6 seats, please call our group bookings team."},
		{"anything else", errors.New("timetable server down"), "Something went wrong. Please try again."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := tickets.CustomerMessage(c.err); got != c.want {
				t.Errorf("CustomerMessage(%v) = %q, want %q", c.err, got, c.want)
			}
		})
	}
}
