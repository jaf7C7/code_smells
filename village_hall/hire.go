package hall

import "fmt"

type Hiring struct {
	Room      string
	Hirer     string
	Day       string
	StartHour int
	Hours     int
}

func (h *Hall) AddRoom(room string, pencePerHour int) {
	h.roomRates[room] = pencePerHour
}

func (h *Hall) Hire(hiring Hiring) (int, error) {
	rate, ok := h.roomRates[hiring.Room]
	if !ok {
		return 0, fmt.Errorf("no room called %q", hiring.Room)
	}
	for _, other := range h.hirings {
		if clash(hiring, other) {
			return 0, fmt.Errorf("%s is already hired by %s", hiring.Room, other.Hirer)
		}
	}
	h.hirings = append(h.hirings, hiring)
	return hiring.Hours * rate, nil
}

func (h *Hall) HiringsOn(day string) []Hiring {
	var onDay []Hiring
	for _, hiring := range h.hirings {
		if hiring.Day == day {
			onDay = append(onDay, hiring)
		}
	}
	return onDay
}

func clash(a, b Hiring) bool {
	return a.Room == b.Room && a.Day == b.Day &&
		a.StartHour < b.StartHour+b.Hours && b.StartHour < a.StartHour+a.Hours
}
