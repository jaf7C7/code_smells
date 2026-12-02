package frontdesk

import (
	"fmt"
	"strings"

	waitlist "restaurant_waitlist"
)

func Board(w *waitlist.Waitlist) string {
	w.Lock()
	defer w.Unlock()
	var b strings.Builder
	for i, p := range w.Parties {
		fmt.Fprintf(&b, "%d. %s (%d)\n", i+1, p.Name, p.Size)
	}
	return b.String()
}

func Walkout(w *waitlist.Waitlist, name string) bool {
	w.Lock()
	defer w.Unlock()
	position := w.Position(name)
	if position == 0 {
		return false
	}
	w.Remove(position - 1)
	return true
}
