package bar

import "time"

func FixClock(t time.Time) (restore func()) {
	saved := now
	now = func() time.Time { return t }
	return func() { now = saved }
}
