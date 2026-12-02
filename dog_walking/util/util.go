package util

import (
	"fmt"
	"strings"
	"time"
)

func FormatPence(pence int) string {
	return fmt.Sprintf("£%d.%02d", pence/100, pence%100)
}

func Plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func WeekStart(t time.Time) time.Time {
	daysSinceMonday := (int(t.Weekday()) + 6) % 7
	return time.Date(t.Year(), t.Month(), t.Day()-daysSinceMonday, 0, 0, 0, 0, t.Location())
}

func Initials(name string) string {
	var initials strings.Builder
	for _, word := range strings.Fields(name) {
		initials.WriteString(strings.ToUpper(word[:1]))
	}
	return initials.String()
}
