package lets

import (
	"fmt"
	"strings"
	"time"
)

type Stay struct {
	Cottage   string
	Guests    int
	Arrive    time.Time
	Depart    time.Time
	Cancelled bool
}

type Booking struct {
	Ref   string
	Guest string
	Stays []Stay
}

func Confirmation(b Booking, loc *time.Location) string {
	lines := []string{fmt.Sprintf("Booking %s for %s", b.Ref, b.Guest)}
	for _, stay := range b.Stays {
		if stay.Cancelled {
			continue
		}
		lines = append(lines, stayLine(stay, loc))
	}
	return strings.Join(lines, "\n")
}

func stayLine(s Stay, loc *time.Location) string {
	guests := fmt.Sprintf("%d guests", s.Guests)
	if s.Guests == 1 {
		guests = "1 guest"
	}
	return fmt.Sprintf("%s (%s): %s", s.Cottage, guests, dates(s, loc))
}

func dates(s Stay, loc *time.Location) string {
	return fmt.Sprintf("check in from %s, check out by %s", when(s.Arrive, loc), when(s.Depart, loc))
}

func when(t time.Time, loc *time.Location) string {
	return t.In(loc).Format("Mon 2 Jan 15:04")
}
