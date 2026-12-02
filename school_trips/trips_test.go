package trips_test

import (
	"slices"
	"testing"

	trips "school_trips"
)

func museumTrip() trips.Trip {
	school := &trips.School{Name: "Hillside Primary", OfficePhone: "01632 960001"}
	insurer := &trips.Insurer{Name: "Safeway Cover", Phone: "0800 555 0101"}
	return trips.Trip{
		Destination: "the Science Museum",
		Leader:      &trips.Teacher{Name: "Ms Okafor", Mobile: "07700 900123", School: school},
		Coach: &trips.Coach{
			Registration: "YK21 BUS",
			Operator:     &trips.Operator{Name: "Dales Coaches", Insurer: insurer},
		},
	}
}

func tripInsuredBy(insurerName string) trips.Trip {
	trip := museumTrip()
	trip.Coach = &trips.Coach{
		Registration: "AB12 CDE",
		Operator:     &trips.Operator{Name: "Valley Travel", Insurer: &trips.Insurer{Name: insurerName}},
	}
	return trip
}

func TestEmergencyContactsAreLeaderThenSchoolThenInsurer(t *testing.T) {
	got := trips.EmergencyContacts(museumTrip())
	want := []string{"07700 900123", "01632 960001", "0800 555 0101"}
	if !slices.Equal(got, want) {
		t.Errorf("EmergencyContacts = %q, want %q", got, want)
	}
}

func TestClaimLetterIsAddressedToTheCoachOperatorsInsurer(t *testing.T) {
	got := trips.ClaimLetter(museumTrip())
	want := "Dear Safeway Cover, Hillside Primary wishes to claim for coach YK21 BUS " +
		"(operated by Dales Coaches) on the trip to the Science Museum."
	if got != want {
		t.Errorf("ClaimLetter =\n%q\nwant\n%q", got, want)
	}
}

func TestTripsWithCoachesFromTheSameInsurerShareAnInsurer(t *testing.T) {
	if !trips.SameInsurer(museumTrip(), tripInsuredBy("Safeway Cover")) {
		t.Error("SameInsurer = false, want true")
	}
}

func TestTripsWithCoachesFromDifferentInsurersDoNot(t *testing.T) {
	if trips.SameInsurer(museumTrip(), tripInsuredBy("Coachguard")) {
		t.Error("SameInsurer = true, want false")
	}
}
