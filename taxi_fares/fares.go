package taxi

import "time"

type Journey struct {
	Metres  int
	Waiting time.Duration
	Start   time.Time
}

func Fare(j Journey) int {
	fare := 350 + distanceCharge(j.Metres) + int(j.Waiting/(30*time.Second))*20
	if isNight(j.Start) {
		fare = fare * 3 / 2
	}
	return fare
}

func Quote(metres int) (day, night int) {
	day = 350 + distanceCharge(metres)
	return day, day * 3 / 2
}

func distanceCharge(metres int) int {
	if metres <= 1000 {
		return 0
	}
	return (metres - 1000 + 199) / 200 * 20
}

func isNight(t time.Time) bool {
	return t.Hour() >= 22 || t.Hour() < 6
}
