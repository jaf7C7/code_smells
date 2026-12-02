package survey

import (
	"bufio"
	"io"
	"log"
	"strconv"
	"strings"
	"time"
)

type Sighting struct {
	Date    time.Time
	Species string
	Count   int
}

func Parse(r io.Reader) ([]Sighting, error) {
	var sightings []Sighting
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		fields := strings.Split(line, ",")
		if len(fields) != 3 {
			log.Printf("survey: skipping %q", line)
			continue
		}
		date, err := time.Parse(time.DateOnly, fields[0])
		if err != nil {
			continue
		}
		count, _ := strconv.Atoi(fields[2])
		sightings = append(sightings, Sighting{Date: date, Species: fields[1], Count: count})
	}
	return sightings, nil
}

func Totals(sightings []Sighting) map[string]int {
	totals := map[string]int{}
	for _, s := range sightings {
		totals[s.Species] += s.Count
	}
	return totals
}

func BusiestDay(sightings []Sighting) (time.Time, int) {
	perDay := map[time.Time]int{}
	var busiest time.Time
	for _, s := range sightings {
		perDay[s.Date] += s.Count
		if perDay[s.Date] > perDay[busiest] {
			busiest = s.Date
		}
	}
	return busiest, perDay[busiest]
}
