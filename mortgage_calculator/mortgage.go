package mortgage

import (
	"errors"
	"math"
)

const (
	monthsPerYear  = 12
	incomeMultiple = 4.5
)

type Mortgage struct {
	Principal  int64
	AnnualRate float64
	Years      int
}

type Month struct {
	Number   int
	Interest int64
	Repaid   int64
	Balance  int64
}

func (m Mortgage) MonthlyPayment() (int64, error) {
	if m.Principal <= 0 || m.Years <= 0 {
		return 0, errors.New("a mortgage needs a positive amount and term")
	}
	months := int64(m.Years * monthsPerYear)
	rate := m.monthlyRate()
	if rate == 0 {
		return (m.Principal + months - 1) / months, nil
	}
	payment := float64(m.Principal) * rate / (1 - math.Pow(1+rate, -float64(months)))
	return int64(math.Ceil(payment)), nil
}

func (m Mortgage) Schedule() ([]Month, error) {
	payment, err := m.MonthlyPayment()
	if err != nil {
		return nil, err
	}
	var months []Month
	balance := m.Principal
	for n := 1; balance > 0; n++ {
		interest := int64(math.Round(float64(balance) * m.monthlyRate()))
		repaid := min(payment-interest, balance)
		balance -= repaid
		months = append(months, Month{Number: n, Interest: interest, Repaid: repaid, Balance: balance})
	}
	return months, nil
}

func (m Mortgage) monthlyRate() float64 {
	return m.AnnualRate / 100 / monthsPerYear
}

func MaxLoan(annualIncome int64) int64 {
	return int64(float64(annualIncome) * incomeMultiple)
}
