package karting

import (
	"cmp"
	"fmt"
	"slices"
	"time"
)

type Lap struct {
	Driver string
	Time   time.Duration
}

type Session struct {
	laps  []Lap
	total time.Duration
}

func NewSession(laps []Lap) *Session {
	s := &Session{laps: laps}
	for _, lap := range laps {
		s.total += lap.Time
	}
	return s
}

func (s *Session) Record(lap Lap) {
	s.laps = append(s.laps, lap)
	s.total += lap.Time
}

func (s *Session) Disqualify(driver string) {
	for _, lap := range s.laps {
		if lap.Driver == driver {
			s.total -= lap.Time
		}
	}
	s.laps = slices.DeleteFunc(s.laps, func(lap Lap) bool { return lap.Driver == driver })
}

func (s *Session) Laps() []Lap {
	return s.laps
}

func (s *Session) Fastest() []Lap {
	slices.SortFunc(s.laps, func(a, b Lap) int { return cmp.Compare(a.Time, b.Time) })
	return s.laps
}

func (s *Session) TrackTime() string {
	seconds := int(s.total.Seconds())
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
