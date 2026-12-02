package schedule

import "fmt"

type Show struct {
	Title       string
	StartHour   int
	StartMinute int
	EndHour     int
	EndMinute   int
}

func minutesSinceMidnight(hour, minute int) int {
	return hour*60 + minute
}

func formatTime(hour, minute int) string {
	return fmt.Sprintf("%02d:%02d", hour, minute)
}

func (s Show) Length() int {
	return minutesSinceMidnight(s.EndHour, s.EndMinute) - minutesSinceMidnight(s.StartHour, s.StartMinute)
}

func (s Show) Slot() string {
	return formatTime(s.StartHour, s.StartMinute) + "-" + formatTime(s.EndHour, s.EndMinute) + " " + s.Title
}

func (s Show) OnAirAt(hour, minute int) bool {
	now := minutesSinceMidnight(hour, minute)
	return minutesSinceMidnight(s.StartHour, s.StartMinute) <= now && now < minutesSinceMidnight(s.EndHour, s.EndMinute)
}

func Clash(a, b Show) bool {
	return minutesSinceMidnight(a.StartHour, a.StartMinute) < minutesSinceMidnight(b.EndHour, b.EndMinute) &&
		minutesSinceMidnight(b.StartHour, b.StartMinute) < minutesSinceMidnight(a.EndHour, a.EndMinute)
}
