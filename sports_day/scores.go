package sportsday

import (
	"cmp"
	"maps"
	"slices"
)

type Race struct {
	Event     string
	Finishers []string
}

type Scorer struct {
	houses map[string]string
	races  []Race
	points map[string]int
}

func (s *Scorer) LoadHouses(houses map[string]string) {
	s.houses = houses
}

func (s *Scorer) LoadRaces(races []Race) {
	s.races = append(s.races, races...)
}

func (s *Scorer) Tally() {
	s.points = map[string]int{}
	for _, race := range s.races {
		for place, pupil := range race.Finishers {
			s.points[s.houses[pupil]] += pointsFor(place + 1)
		}
	}
}

func (s *Scorer) Points(house string) int {
	return s.points[house]
}

func (s *Scorer) Standings() []string {
	houses := slices.Collect(maps.Keys(s.points))
	slices.SortFunc(houses, func(a, b string) int {
		if c := cmp.Compare(s.points[b], s.points[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	return houses
}

func pointsFor(place int) int {
	switch place {
	case 1:
		return 5
	case 2:
		return 3
	case 3:
		return 1
	default:
		return 0
	}
}
