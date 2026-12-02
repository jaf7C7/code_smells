package crossing

import (
	"errors"
	"time"
)

type Signal struct {
	Traffic    string
	Pedestrian string
}

type Timings struct {
	Amber     time.Duration
	Walk      time.Duration
	Clearance time.Duration
}

type Crossing struct {
	timings Timings
	show    func(Signal)
}

func New(timings Timings, show func(Signal)) (*Crossing, error) {
	if timings.Amber <= 0 || timings.Walk <= 0 || timings.Clearance <= 0 {
		return nil, errors.New("every phase needs a positive duration")
	}
	return &Crossing{timings: timings, show: show}, nil
}

func (c *Crossing) Cross() {
	c.show(Signal{Traffic: "amber", Pedestrian: "red man"})
	time.Sleep(c.timings.Amber)
	c.show(Signal{Traffic: "red", Pedestrian: "green man"})
	time.Sleep(c.timings.Walk)
	c.show(Signal{Traffic: "flashing amber", Pedestrian: "flashing green man"})
	time.Sleep(c.timings.Clearance)
	c.show(Signal{Traffic: "green", Pedestrian: "red man"})
}
