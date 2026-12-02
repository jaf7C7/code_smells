package waitlist

import (
	"fmt"
	"sync"
)

const largestParty = 8

type Waitlist struct {
	sync.Mutex
	Queue
	maxParties int
}

func New(maxParties int) *Waitlist {
	return &Waitlist{maxParties: maxParties}
}

func (w *Waitlist) Join(p Party) error {
	w.Lock()
	defer w.Unlock()
	if p.Size < 1 || p.Size > largestParty {
		return fmt.Errorf("%s: we seat parties of 1 to %d", p.Name, largestParty)
	}
	if len(w.Parties) >= w.maxParties {
		return fmt.Errorf("%s: the waitlist is full", p.Name)
	}
	if w.Position(p.Name) > 0 {
		return fmt.Errorf("%s is already waiting", p.Name)
	}
	w.Add(p)
	return nil
}

func (w *Waitlist) Seat(tableSeats int) (Party, bool) {
	w.Lock()
	defer w.Unlock()
	for i, p := range w.Parties {
		if p.Size <= tableSeats {
			return w.Remove(i), true
		}
	}
	return Party{}, false
}
