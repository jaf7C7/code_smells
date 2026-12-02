package rink

import (
	"fmt"
	"slices"
	"time"
)

const (
	hirePencePerPair     = 350
	sessionPencePerSkate = 900
	resurfaceInterval    = 90 * time.Minute
)

type Rink struct {
	hireShelf         map[int]int
	hireOut           map[int]int
	hireNextTicket    int
	hireTakings       int
	sessionCapacity   int
	sessionBooked     map[string]int
	sessionTakings    int
	lessonMaxPupils   int
	lessonPupils      map[string][]string
	iceLastResurfaced time.Time
}

func New(sessionCapacity, lessonMaxPupils int, opened time.Time) *Rink {
	return &Rink{
		hireShelf:         map[int]int{},
		hireOut:           map[int]int{},
		hireNextTicket:    1,
		sessionCapacity:   sessionCapacity,
		sessionBooked:     map[string]int{},
		lessonMaxPupils:   lessonMaxPupils,
		lessonPupils:      map[string][]string{},
		iceLastResurfaced: opened,
	}
}

func (r *Rink) StockSkates(size, pairs int) {
	r.hireShelf[size] += pairs
}

func (r *Rink) HireSkates(size int) (int, error) {
	if r.hireShelf[size] == 0 {
		return 0, fmt.Errorf("no size %d skates left", size)
	}
	r.hireShelf[size]--
	ticket := r.hireNextTicket
	r.hireNextTicket++
	r.hireOut[ticket] = size
	r.hireTakings += hirePencePerPair
	return ticket, nil
}

func (r *Rink) ReturnSkates(ticket int) error {
	size, ok := r.hireOut[ticket]
	if !ok {
		return fmt.Errorf("no skates out on ticket %d", ticket)
	}
	delete(r.hireOut, ticket)
	r.hireShelf[size]++
	return nil
}

func (r *Rink) HireTakings() int {
	return r.hireTakings
}

func (r *Rink) BookSession(session string, skaters int) error {
	if r.sessionBooked[session]+skaters > r.sessionCapacity {
		return fmt.Errorf("%s: only %d places left", session, r.sessionCapacity-r.sessionBooked[session])
	}
	r.sessionBooked[session] += skaters
	r.sessionTakings += skaters * sessionPencePerSkate
	return nil
}

func (r *Rink) PlacesLeft(session string) int {
	return r.sessionCapacity - r.sessionBooked[session]
}

func (r *Rink) SessionTakings() int {
	return r.sessionTakings
}

func (r *Rink) JoinLesson(coach, pupil string) error {
	if len(r.lessonPupils[coach]) == r.lessonMaxPupils {
		return fmt.Errorf("%s's lesson is full", coach)
	}
	r.lessonPupils[coach] = append(r.lessonPupils[coach], pupil)
	return nil
}

func (r *Rink) Pupils(coach string) []string {
	return slices.Clone(r.lessonPupils[coach])
}

func (r *Rink) Resurfaced(at time.Time) {
	r.iceLastResurfaced = at
}

func (r *Rink) ResurfaceDue(now time.Time) bool {
	return now.Sub(r.iceLastResurfaced) >= resurfaceInterval
}
