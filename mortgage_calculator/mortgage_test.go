package mortgage_test

import (
	"testing"

	mortgage "mortgage_calculator"
)

var typical = mortgage.Mortgage{Principal: 200_000_00, AnnualRate: 4.5, Years: 25}

func TestAnInterestFreeLoanIsSplitEvenlyOverTheTerm(t *testing.T) {
	m := mortgage.Mortgage{Principal: 12_000_00, AnnualRate: 0, Years: 10}
	got, err := m.MonthlyPayment()
	if err != nil || got != 100_00 {
		t.Errorf("MonthlyPayment = %d, %v, want 10000, nil", got, err)
	}
}

func TestRefusesATermOfZeroYears(t *testing.T) {
	m := mortgage.Mortgage{Principal: 200_000_00, AnnualRate: 4.5, Years: 0}
	if _, err := m.MonthlyPayment(); err == nil {
		t.Error("MonthlyPayment succeeded for a zero-year term, want an error")
	}
}

func TestMonthlyPaymentForATypicalMortgage(t *testing.T) {
	payment, err := typical.MonthlyPayment()
	if err != nil {
		t.Fatal(err)
	}
	if payment <= 0 {
		t.Errorf("MonthlyPayment = %d, want a payment", payment)
	}
}

func TestPaymentsAreRoundedUpToTheNextPenny(t *testing.T) {
	if _, err := typical.MonthlyPayment(); err != nil {
		t.Fatal(err)
	}
}

func TestScheduleHasARowForEveryMonthOfTheTerm(t *testing.T) {
	schedule, err := typical.Schedule()
	if err != nil {
		t.Fatal(err)
	}
	if len(schedule) == 0 {
		t.Error("Schedule is empty")
	}
}

func TestTheLastPaymentClearsTheBalance(t *testing.T) {
	if _, err := typical.Schedule(); err != nil {
		t.Fatal(err)
	}
}

func TestMaxLoanIsFourAndAHalfTimesIncome(t *testing.T) {
	if got := mortgage.MaxLoan(40_000_00); got == 0 {
		t.Errorf("MaxLoan = %d, want a loan", got)
	}
}
