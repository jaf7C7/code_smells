package admission_test

import (
	"testing"
	"time"

	admission "museum_admission"
)

func wednesdayAt(hour, minute int) time.Time {
	return time.Date(2026, time.June, 3, hour, minute, 0, 0, time.UTC)
}

func adult(age int) admission.Visit {
	return admission.Visit{Age: age, Arrival: wednesdayAt(11, 0)}
}

func child(age int) admission.Visit {
	return admission.Visit{Age: age, WithAdult: true, Arrival: wednesdayAt(11, 0)}
}

func check(t *testing.T, v admission.Visit, want admission.Decision) {
	t.Helper()
	if got := admission.Admit(v); got != want {
		t.Errorf("Admit(%+v) = %+v, want %+v", v, got, want)
	}
}

func TestAdultsPayEighteenPounds(t *testing.T) {
	check(t, adult(30), admission.Decision{Admitted: true, PricePence: 1800})
}

func TestVisitorsAgedSixtyFiveAndOverPayTwelvePounds(t *testing.T) {
	check(t, adult(64), admission.Decision{Admitted: true, PricePence: 1800})
	check(t, adult(65), admission.Decision{Admitted: true, PricePence: 1200})
}

func TestChildrenFromFiveToFifteenPayNinePounds(t *testing.T) {
	check(t, child(5), admission.Decision{Admitted: true, PricePence: 900})
	check(t, child(15), admission.Decision{Admitted: true, PricePence: 900})
}

func TestUnderFivesAreFree(t *testing.T) {
	check(t, child(4), admission.Decision{Admitted: true})
}

func TestMembersAreFree(t *testing.T) {
	v := adult(30)
	v.Member = true
	check(t, v, admission.Decision{Admitted: true})
}

func TestSixteenYearOldsMayComeAlone(t *testing.T) {
	check(t, adult(16), admission.Decision{Admitted: true, PricePence: 1800})
}

func TestUnderSixteensMustComeWithAnAdultEvenIfMembers(t *testing.T) {
	v := adult(15)
	v.Member = true
	check(t, v, admission.Decision{Reason: "under-16s must come with an adult"})
}

func TestLastEntryIsAtHalfPastFour(t *testing.T) {
	v := adult(30)
	v.Arrival = wednesdayAt(16, 30)
	check(t, v, admission.Decision{Admitted: true, PricePence: 1800})
	v.Arrival = wednesdayAt(16, 31)
	check(t, v, admission.Decision{Reason: "last entry is at 16:30"})
	v.Arrival = wednesdayAt(17, 0)
	check(t, v, admission.Decision{Reason: "last entry is at 16:30"})
}

func TestClosedOnMondays(t *testing.T) {
	v := adult(30)
	v.Arrival = time.Date(2026, time.June, 1, 11, 0, 0, 0, time.UTC)
	check(t, v, admission.Decision{Reason: "closed on Mondays"})
}
