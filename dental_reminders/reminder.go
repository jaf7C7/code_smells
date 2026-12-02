package reminders

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNoMobile = errors.New("no mobile number")
	ErrInPast   = errors.New("appointment has already happened")
)

type Patient struct {
	Name   string
	Mobile string
	New    bool
}

type Appointment struct {
	Patient Patient
	Dentist string
	At      time.Time
}

func Text(a Appointment, now time.Time) (string, error) {
	if a.Patient.Mobile == "" {
		return "", fmt.Errorf("reminder for %s: %w", a.Patient.Name, ErrNoMobile)
	}
	if a.At.Before(now) {
		return "", fmt.Errorf("reminder for %s at %s: %w", a.Patient.Name, a.At.Format("2 Jan 15:04"), ErrInPast)
	}

	lines := []string{
		fmt.Sprintf("Hi %s,", firstName(a.Patient.Name)),
		fmt.Sprintf("Your appointment with %s is %s.", a.Dentist, when(a.At, now)),
	}
	if a.Patient.New {
		lines = append(lines, "As a new patient, please arrive 10 minutes early to fill in a medical history form.")
	}
	lines = append(lines, "Reply C to cancel.", "Brightside Dental")
	return strings.Join(lines, "\n"), nil
}

func firstName(name string) string {
	first, _, _ := strings.Cut(name, " ")
	return first
}

func when(at, now time.Time) string {
	tomorrow := now.AddDate(0, 0, 1)
	if at.Year() == tomorrow.Year() && at.YearDay() == tomorrow.YearDay() {
		return "tomorrow at " + at.Format("15:04")
	}
	return at.Format("on Mon 2 Jan at 15:04")
}
