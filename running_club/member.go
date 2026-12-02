package club

import "time"

type Race struct {
	Name string
	Km   float64
	Time time.Duration
}

type Member struct {
	Name      string
	Joined    time.Time
	PaidUntil time.Time
	Races     []Race
}
