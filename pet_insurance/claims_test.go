package insurance_test

import (
	"strings"
	"testing"
	"time"

	insurance "pet_insurance"
)

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func policy() insurance.Policy {
	return insurance.Policy{
		Holder:           "Sam",
		Pet:              insurance.Pet{Name: "Biscuit", Born: date(2022, time.March, 10)},
		Starts:           date(2026, time.January, 1),
		ExcessPence:      10000,
		AnnualLimitPence: 500000,
	}
}

func claim(billPence int) insurance.Claim {
	return insurance.Claim{Treatment: "X-ray", Date: date(2026, time.June, 15), BillPence: billPence}
}

func settle(t *testing.T, p insurance.Policy, c insurance.Claim) string {
	t.Helper()
	letter, err := insurance.Settle(p, c)
	if err != nil {
		t.Fatalf("Settle: %v", err)
	}
	return letter
}

func value(letter, label string) string {
	for _, line := range strings.Split(letter, "\n") {
		if after, found := strings.CutPrefix(line, label+": "); found {
			return after
		}
	}
	return ""
}

func TestLetterIsAddressedToThePolicyHolder(t *testing.T) {
	letter := settle(t, policy(), claim(25000))
	if first := strings.Split(letter, "\n")[0]; first != "Dear Sam," {
		t.Errorf("first line = %q, want %q", first, "Dear Sam,")
	}
}

func TestLetterDescribesTheClaim(t *testing.T) {
	letter := settle(t, policy(), claim(25000))
	if got, want := value(letter, "Claim"), "X-ray for Biscuit on 2026-06-15"; got != want {
		t.Errorf("Claim = %q, want %q", got, want)
	}
}

func TestPaysTheBillLessTheExcess(t *testing.T) {
	letter := settle(t, policy(), claim(25000))
	if got := value(letter, "We will pay"); got != "£150.00" {
		t.Errorf("We will pay = %q, want £150.00", got)
	}
}

func TestBillSmallerThanTheExcessPaysNothing(t *testing.T) {
	letter := settle(t, policy(), claim(6050))
	if got := value(letter, "Excess"); got != "£60.50" {
		t.Errorf("Excess = %q, want £60.50", got)
	}
	if got := value(letter, "We will pay"); got != "£0.00" {
		t.Errorf("We will pay = %q, want £0.00", got)
	}
}

func TestOwnersOfPetsAgedEightOrMorePayAFifthOfTheBillAfterTheExcess(t *testing.T) {
	p := policy()
	p.Pet.Born = date(2018, time.June, 15)
	letter := settle(t, p, claim(30000))
	if got := value(letter, "Co-payment (20% from age 8)"); got != "£40.00" {
		t.Errorf("Co-payment = %q, want £40.00", got)
	}
	if got := value(letter, "We will pay"); got != "£160.00" {
		t.Errorf("We will pay = %q, want £160.00", got)
	}
}

func TestNoCoPaymentTheDayBeforeTheEighthBirthday(t *testing.T) {
	p := policy()
	p.Pet.Born = date(2018, time.June, 16)
	letter := settle(t, p, claim(30000))
	if got := value(letter, "We will pay"); got != "£200.00" {
		t.Errorf("We will pay = %q, want £200.00", got)
	}
}

func TestPaymentIsCappedAtWhatIsLeftOfTheAnnualLimit(t *testing.T) {
	p := policy()
	p.PaidThisYearPence = 495000
	letter := settle(t, p, claim(25000))
	if got := value(letter, "Annual limit left"); got != "£50.00" {
		t.Errorf("Annual limit left = %q, want £50.00", got)
	}
	if got := value(letter, "We will pay"); got != "£50.00" {
		t.Errorf("We will pay = %q, want £50.00", got)
	}
}

func TestRefusesTreatmentInTheFirstFourteenDays(t *testing.T) {
	c := claim(25000)
	c.Date = date(2026, time.January, 14)
	if _, err := insurance.Settle(policy(), c); err == nil {
		t.Error("Settle succeeded for treatment on day 14, want an error")
	}
}

func TestCoversTreatmentFromTheFifteenthDay(t *testing.T) {
	c := claim(25000)
	c.Date = date(2026, time.January, 15)
	if _, err := insurance.Settle(policy(), c); err != nil {
		t.Errorf("Settle on day 15 = %v, want no error", err)
	}
}

func TestRefusesTreatmentAfterThePolicyYear(t *testing.T) {
	c := claim(25000)
	c.Date = date(2027, time.January, 1)
	if _, err := insurance.Settle(policy(), c); err == nil {
		t.Error("Settle succeeded for treatment after the policy year, want an error")
	}
}
