package insurance

import (
	"fmt"
	"strings"
	"time"
)

const (
	waitingPeriodDays = 14
	coPaymentAge      = 8
	coPaymentPercent  = 20
)

type Pet struct {
	Name string
	Born time.Time
}

type Policy struct {
	Holder            string
	Pet               Pet
	Starts            time.Time
	ExcessPence       int
	AnnualLimitPence  int
	PaidThisYearPence int
}

type Claim struct {
	Treatment string
	Date      time.Time
	BillPence int
}

func Settle(policy Policy, claim Claim) (string, error) {
	coverStarts := policy.Starts.AddDate(0, 0, waitingPeriodDays)
	if claim.Date.Before(coverStarts) {
		return "", fmt.Errorf("treatment on %s is before cover starts on %s",
			claim.Date.Format(time.DateOnly), coverStarts.Format(time.DateOnly))
	}
	coverEnds := policy.Starts.AddDate(1, 0, 0)
	if !claim.Date.Before(coverEnds) {
		return "", fmt.Errorf("treatment on %s is after cover ended on %s",
			claim.Date.Format(time.DateOnly), coverEnds.Format(time.DateOnly))
	}

	age := claim.Date.Year() - policy.Pet.Born.Year()
	if policy.Pet.Born.AddDate(age, 0, 0).After(claim.Date) {
		age--
	}

	excess := min(policy.ExcessPence, claim.BillPence)
	afterExcess := claim.BillPence - excess
	coPayment := 0
	if age >= coPaymentAge {
		coPayment = afterExcess * coPaymentPercent / 100
	}
	payable := afterExcess - coPayment
	limitLeft := policy.AnnualLimitPence - policy.PaidThisYearPence
	limited := payable > limitLeft
	if limited {
		payable = limitLeft
	}

	lines := []string{
		fmt.Sprintf("Dear %s,", policy.Holder),
		fmt.Sprintf("Claim: %s for %s on %s", claim.Treatment, policy.Pet.Name, claim.Date.Format(time.DateOnly)),
		fmt.Sprintf("Vet's bill: %s", pounds(claim.BillPence)),
		fmt.Sprintf("Excess: %s", pounds(excess)),
	}
	if coPayment > 0 {
		lines = append(lines, fmt.Sprintf("Co-payment (%d%% from age %d): %s", coPaymentPercent, coPaymentAge, pounds(coPayment)))
	}
	if limited {
		lines = append(lines, fmt.Sprintf("Annual limit left: %s", pounds(limitLeft)))
	}
	lines = append(lines, fmt.Sprintf("We will pay: %s", pounds(payable)))
	return strings.Join(lines, "\n"), nil
}

func pounds(pence int) string {
	return fmt.Sprintf("£%d.%02d", pence/100, pence%100)
}
