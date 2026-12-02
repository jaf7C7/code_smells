package bar

import "time"

const (
	happyHourStarts     = 17
	happyHourEnds       = 19
	happyHourPercentOff = 25
)

type Drink struct {
	Name  string
	Pence int
}

var now = time.Now

func IsHappyHour() bool {
	t := now()
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return false
	}
	return t.Hour() >= happyHourStarts && t.Hour() < happyHourEnds
}

func Price(d Drink) int {
	if IsHappyHour() {
		return d.Pence * (100 - happyHourPercentOff) / 100
	}
	return d.Pence
}

func Tab(drinks []Drink) int {
	total := 0
	for _, d := range drinks {
		total += Price(d)
	}
	return total
}
