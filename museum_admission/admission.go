package admission

import (
	"fmt"
	"time"
)

const (
	lastEntryHour       = 16
	lastEntryMinute     = 30
	minUnaccompaniedAge = 16
	freeUnderAge        = 5
	concessionAge       = 65
	childPence          = 900
	concessionPence     = 1200
	adultPence          = 1800
)

type Visit struct {
	Age       int
	Member    bool
	WithAdult bool
	Arrival   time.Time
}

type Decision struct {
	Admitted   bool
	PricePence int
	Reason     string
}

func Admit(v Visit) Decision {
	if v.Arrival.Weekday() != time.Monday {
		if !afterLastEntry(v.Arrival) {
			if v.Age >= minUnaccompaniedAge || v.WithAdult {
				if v.Member {
					return Decision{Admitted: true}
				} else {
					if v.Age < freeUnderAge {
						return Decision{Admitted: true}
					} else if v.Age < minUnaccompaniedAge {
						return Decision{Admitted: true, PricePence: childPence}
					} else if v.Age >= concessionAge {
						return Decision{Admitted: true, PricePence: concessionPence}
					} else {
						return Decision{Admitted: true, PricePence: adultPence}
					}
				}
			} else {
				return Decision{Reason: fmt.Sprintf("under-%ds must come with an adult", minUnaccompaniedAge)}
			}
		} else {
			return Decision{Reason: fmt.Sprintf("last entry is at %02d:%02d", lastEntryHour, lastEntryMinute)}
		}
	} else {
		return Decision{Reason: "closed on Mondays"}
	}
}

func afterLastEntry(t time.Time) bool {
	return t.Hour() > lastEntryHour || (t.Hour() == lastEntryHour && t.Minute() > lastEntryMinute)
}
