package trips

import "fmt"

type Insurer struct {
	Name  string
	Phone string
}

type Operator struct {
	Name    string
	Insurer *Insurer
}

type Coach struct {
	Registration string
	Operator     *Operator
}

type School struct {
	Name        string
	OfficePhone string
}

type Teacher struct {
	Name   string
	Mobile string
	School *School
}

type Trip struct {
	Destination string
	Leader      *Teacher
	Coach       *Coach
}

func EmergencyContacts(trip Trip) []string {
	return []string{
		trip.Leader.Mobile,
		trip.Leader.School.OfficePhone,
		trip.Coach.Operator.Insurer.Phone,
	}
}

func ClaimLetter(trip Trip) string {
	return fmt.Sprintf("Dear %s, %s wishes to claim for coach %s (operated by %s) on the trip to %s.",
		trip.Coach.Operator.Insurer.Name,
		trip.Leader.School.Name,
		trip.Coach.Registration,
		trip.Coach.Operator.Name,
		trip.Destination)
}

func SameInsurer(a, b Trip) bool {
	return a.Coach.Operator.Insurer.Name == b.Coach.Operator.Insurer.Name
}
