package rota

import (
	"fmt"
	"slices"
	"time"

	"dog_walking/util"
)

const daysPerWeek = 7

type Walk struct {
	Dog    string
	Walker string
	When   time.Time
}

func Week(walks []Walk, anyDay time.Time) []string {
	start := util.WeekStart(anyDay)
	end := start.AddDate(0, 0, daysPerWeek)
	var thisWeek []Walk
	for _, w := range walks {
		if !w.When.Before(start) && w.When.Before(end) {
			thisWeek = append(thisWeek, w)
		}
	}
	slices.SortFunc(thisWeek, func(a, b Walk) int { return a.When.Compare(b.When) })
	var lines []string
	for _, w := range thisWeek {
		lines = append(lines, fmt.Sprintf("%s %s (%s)", w.When.Format("Mon 15:04"), w.Dog, util.Initials(w.Walker)))
	}
	return lines
}
