package timetable

import (
	"fmt"
	"time"
)

const extraTimePercent = 25

type Sitting struct {
	Start        time.Time
	End          time.Time
	ExtraTimeEnd time.Time
	Notice       string
}

func Schedule(subject, paper, room, invigilator string, start time.Time, durationMinutes, candidates, roomSeats, extraTimeCandidates int) (Sitting, error) {
	if candidates > roomSeats {
		return Sitting{}, fmt.Errorf("%s seats %d, but %d candidates are sitting %s %s", room, roomSeats, candidates, subject, paper)
	}
	if extraTimeCandidates > candidates {
		return Sitting{}, fmt.Errorf("%d candidates need extra time, but only %d are sitting %s %s", extraTimeCandidates, candidates, subject, paper)
	}
	duration := time.Duration(durationMinutes) * time.Minute
	sitting := Sitting{Start: start, End: start.Add(duration)}
	sitting.ExtraTimeEnd = sitting.End
	if extraTimeCandidates > 0 {
		sitting.ExtraTimeEnd = sitting.End.Add(duration * extraTimePercent / 100)
	}
	sitting.Notice = fmt.Sprintf("%s %s: %s, %s-%s, invigilator %s",
		subject, paper, room, start.Format("15:04"), sitting.End.Format("15:04"), invigilator)
	if extraTimeCandidates > 0 {
		sitting.Notice += fmt.Sprintf(" (extra time until %s)", sitting.ExtraTimeEnd.Format("15:04"))
	}
	return sitting, nil
}
