package bins

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const daysPerWeek = 7

var binTypes = []string{"general", "recycling", "garden"}

type Round struct {
	Street     string
	Bin        string
	First      time.Time
	EveryWeeks int
}

func ParseRound(line string) Round {
	fields := strings.Split(line, ",")
	if len(fields) != 4 {
		panic(fmt.Sprintf("bin round %q: want street,bin,first date,weeks", line))
	}
	if !slices.Contains(binTypes, fields[1]) {
		panic(fmt.Sprintf("bin round %q: unknown bin %q", line, fields[1]))
	}
	first, err := time.Parse(time.DateOnly, fields[2])
	if err != nil {
		panic(err)
	}
	weeks, err := strconv.Atoi(fields[3])
	if err != nil || weeks < 1 {
		panic(fmt.Sprintf("bin round %q: bad number of weeks", line))
	}
	return Round{Street: fields[0], Bin: fields[1], First: first, EveryWeeks: weeks}
}

func ParseSchedule(text string) []Round {
	var rounds []Round
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			rounds = append(rounds, ParseRound(line))
		}
	}
	return rounds
}

func (r Round) Next(from time.Time) time.Time {
	if !from.After(r.First) {
		return r.First
	}
	period := r.EveryWeeks * daysPerWeek
	daysSince := int(from.Sub(r.First).Hours() / 24)
	periods := (daysSince + period - 1) / period
	return r.First.AddDate(0, 0, periods*period)
}

func ForStreet(rounds []Round, street string) []Round {
	var found []Round
	for _, r := range rounds {
		if strings.EqualFold(r.Street, street) {
			found = append(found, r)
		}
	}
	if len(found) == 0 {
		panic(fmt.Sprintf("no bin rounds for %s", street))
	}
	return found
}

func Upcoming(rounds []Round, street string, from time.Time) []string {
	var lines []string
	for _, r := range ForStreet(rounds, street) {
		lines = append(lines, fmt.Sprintf("%s: %s", r.Bin, r.Next(from).Format("Mon 2 Jan")))
	}
	return lines
}
