package club

import (
	"fmt"
	"time"
)

func Enter(m *Member, race Race, today time.Time) error {
	if m.PaidUntil.Before(today) {
		return fmt.Errorf("%s's membership lapsed on %s", m.Name, m.PaidUntil.Format(time.DateOnly))
	}
	m.Races = append(m.Races, race)
	return nil
}

func BestPace(m Member) (time.Duration, bool) {
	if len(m.Races) == 0 {
		return 0, false
	}
	best := time.Duration(float64(m.Races[0].Time) / m.Races[0].Km)
	for _, r := range m.Races[1:] {
		best = min(best, time.Duration(float64(r.Time)/r.Km))
	}
	return best, true
}
