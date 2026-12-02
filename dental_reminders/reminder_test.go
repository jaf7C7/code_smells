package reminders_test

import (
	"testing"
	"time"

	reminders "dental_reminders"
)

var now = time.Date(2026, 3, 9, 10, 0, 0, 0, time.UTC)

func at(day, hour, minute int) time.Time {
	return time.Date(2026, 3, day, hour, minute, 0, 0, time.UTC)
}

func TestSaysTomorrowForAnAppointmentTheNextDay(t *testing.T) {
	appointment := reminders.Appointment{
		Patient: reminders.Patient{Name: "Nia Evans", Mobile: "07700 900123"},
		Dentist: "Dr Shah",
		At:      at(10, 14, 30),
	}
	got, err := reminders.Text(appointment, now)
	if err != nil {
		t.Fatal(err)
	}
	want := "Hi Nia,\n" +
		"Your appointment with Dr Shah is tomorrow at 14:30.\n" +
		"Reply C to cancel.\n" +
		"Brightside Dental"
	if got != want {
		t.Errorf("Text =\n%s\nwant\n%s", got, want)
	}
}

func TestGivesTheDateForALaterAppointment(t *testing.T) {
	appointment := reminders.Appointment{
		Patient: reminders.Patient{Name: "Nia Evans", Mobile: "07700 900123"},
		Dentist: "Dr Shah",
		At:      at(12, 9, 15),
	}
	got, err := reminders.Text(appointment, now)
	if err != nil {
		t.Fatal(err)
	}
	want := "Hi Nia,\n" +
		"Your appointment with Dr Shah is on Thu 12 Mar at 09:15.\n" +
		"Reply C to cancel.\n" +
		"Brightside Dental"
	if got != want {
		t.Errorf("Text =\n%s\nwant\n%s", got, want)
	}
}

func TestAsksNewPatientsToArriveEarly(t *testing.T) {
	appointment := reminders.Appointment{
		Patient: reminders.Patient{Name: "Nia Evans", Mobile: "07700 900123", New: true},
		Dentist: "Dr Shah",
		At:      at(10, 14, 30),
	}
	got, err := reminders.Text(appointment, now)
	if err != nil {
		t.Fatal(err)
	}
	want := "Hi Nia,\n" +
		"Your appointment with Dr Shah is tomorrow at 14:30.\n" +
		"As a new patient, please arrive 10 minutes early to fill in a medical history form.\n" +
		"Reply C to cancel.\n" +
		"Brightside Dental"
	if got != want {
		t.Errorf("Text =\n%s\nwant\n%s", got, want)
	}
}

func TestGreetsThePatientByFirstName(t *testing.T) {
	appointment := reminders.Appointment{
		Patient: reminders.Patient{Name: "Tomasz Nowak", Mobile: "07700 900456"},
		Dentist: "Dr Shah",
		At:      at(10, 14, 30),
	}
	got, err := reminders.Text(appointment, now)
	if err != nil {
		t.Fatal(err)
	}
	want := "Hi Tomasz,\n" +
		"Your appointment with Dr Shah is tomorrow at 14:30.\n" +
		"Reply C to cancel.\n" +
		"Brightside Dental"
	if got != want {
		t.Errorf("Text =\n%s\nwant\n%s", got, want)
	}
}

func TestRefusesAPatientWithNoMobileNumber(t *testing.T) {
	appointment := reminders.Appointment{
		Patient: reminders.Patient{Name: "Nia Evans"},
		Dentist: "Dr Shah",
		At:      at(10, 14, 30),
	}
	_, err := reminders.Text(appointment, now)
	if err == nil || err.Error() != "reminder for Nia Evans: no mobile number" {
		t.Errorf("Text error = %v, want \"reminder for Nia Evans: no mobile number\"", err)
	}
}

func TestRefusesAnAppointmentThatHasAlreadyHappened(t *testing.T) {
	appointment := reminders.Appointment{
		Patient: reminders.Patient{Name: "Nia Evans", Mobile: "07700 900123"},
		Dentist: "Dr Shah",
		At:      at(9, 8, 45),
	}
	_, err := reminders.Text(appointment, now)
	if err == nil || err.Error() != "reminder for Nia Evans at 9 Mar 08:45: appointment has already happened" {
		t.Errorf("Text error = %v, want \"reminder for Nia Evans at 9 Mar 08:45: appointment has already happened\"", err)
	}
}
