package tolls

import "time"

type Class int

const (
	Motorbike Class = iota
	Car
	Van
	Lorry
)

type Crossing struct {
	Plate    string
	Class    Class
	At       time.Time
	Electric bool
	Lane     int
	Axles    int
}

type Tariff struct {
	Base          map[Class]int
	PeakExtraPct  int
	PeakStartHour int
	PeakEndHour   int
}

func (t Tariff) Charge(c Crossing) int {
	if c.Class == Motorbike {
		return 0
	}
	pence := t.Base[c.Class]
	if h := c.At.Hour(); h >= t.PeakStartHour && h < t.PeakEndHour {
		pence += pence * t.PeakExtraPct / 100
	}
	if c.Electric {
		pence /= 2
	}
	return pence
}
