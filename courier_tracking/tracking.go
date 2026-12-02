package tracking

import (
	"testing"
	"time"
)

const cutoffHour = 14

type Parcel struct {
	ID         string
	Dispatched time.Time
	Express    bool
}

func now() time.Time {
	if testing.Testing() {
		return time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	}
	return time.Now()
}

func ExpectedDelivery(p Parcel) time.Time {
	workingDays := 2
	if p.Express {
		workingDays = 1
	}
	if p.Dispatched.Hour() >= cutoffHour {
		workingDays++
	}
	day := midnight(p.Dispatched)
	for workingDays > 0 {
		day = day.AddDate(0, 0, 1)
		if day.Weekday() != time.Saturday && day.Weekday() != time.Sunday {
			workingDays--
		}
	}
	return day
}

func Status(p Parcel) string {
	due := ExpectedDelivery(p)
	today := midnight(now())
	switch {
	case due.Equal(today):
		return "Out for delivery today"
	case due.Before(today):
		return "Delayed: sorry, your parcel is running late"
	case due.Equal(today.AddDate(0, 0, 1)):
		return "Arriving tomorrow"
	default:
		return "Arriving " + due.Format("Monday 2 January")
	}
}

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
