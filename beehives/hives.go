package hives

import "fmt"

const (
	framesPerSuper       = 10
	kgPerCappedFrame     = 2.5
	harvestPercent       = 80
	addSuperPercent      = 50
	maxSupers            = 4
	poundsPerKilogram    = 2.20462
	winterStoresKgNeeded = 18
)

type Hive struct {
	Name         string
	Supers       int
	CappedFrames int
	queenSeen    bool
}

func NewHive(name string, supers, cappedFrames int) (Hive, error) {
	if supers < 0 || cappedFrames < 0 || cappedFrames > supers*framesPerSuper {
		return Hive{}, fmt.Errorf("%s: %d capped frames won't fit in %d supers", name, cappedFrames, supers)
	}
	return Hive{Name: name, Supers: supers, CappedFrames: cappedFrames}, nil
}

func HoneyKg(h Hive) float64 {
	return float64(h.CappedFrames) * kgPerCappedFrame
}

func Status(h Hive) string {
	if h.Supers == 0 {
		return "add a super"
	}
	capacity := h.Supers * framesPerSuper
	if h.CappedFrames*100 >= capacity*harvestPercent {
		return "ready to harvest"
	}
	if h.CappedFrames*100 >= capacity*addSuperPercent {
		return "add a super"
	}
	if h.CappedFrames > capacity {
		return "overflowing"
	}
	return "building up"
	// if h.CappedFrames == 0 {
	// 	return "check the queen"
	// }
}

func Harvest(hives []Hive) (kg float64, ready []string) {
	for _, h := range hives {
		if Status(h) == "ready to harvest" {
			kg += HoneyKg(h)
			ready = append(ready, h.Name)
		}
	}
	return kg, ready
}

func inPounds(kg float64) float64 {
	return kg * poundsPerKilogram
}

func enoughForWinter(h Hive) bool {
	return HoneyKg(h) >= winterStoresKgNeeded
}
