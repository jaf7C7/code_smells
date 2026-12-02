package tickets

import "fmt"

const maxSeatsPerBooking = 6

type Reservations struct {
	free map[string]int
}

func NewReservations(free map[string]int) *Reservations {
	r := &Reservations{free: map[string]int{}}
	for train, seats := range free {
		r.free[train] = seats
	}
	return r
}

func (r *Reservations) Reserve(train string, seats int) error {
	if seats > maxSeatsPerBooking {
		return fmt.Errorf("cannot book %d seats: the limit is %d per booking", seats, maxSeatsPerBooking)
	}
	free, ok := r.free[train]
	if !ok {
		return fmt.Errorf("no train %s", train)
	}
	if free < seats {
		return fmt.Errorf("train %s is sold out (%d seats left)", train, free)
	}
	r.free[train] = free - seats
	return nil
}

func (r *Reservations) SeatsLeft(train string) int {
	return r.free[train]
}
