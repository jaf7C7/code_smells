package listings

import (
	"fmt"
	"time"
)

type Delay struct {
	minutes int
}

func (d Delay) After(t time.Time) time.Time {
	return t.Add(time.Duration(d.minutes) * time.Minute)
}

var (
	adverts  = Delay{minutes: 20}
	cleaning = Delay{minutes: 15}
)

type Screening struct {
	Title   string
	Start   time.Time
	Runtime time.Duration
}

func (s Screening) FilmStarts() time.Time {
	return adverts.After(s.Start)
}

func (s Screening) Ends() time.Time {
	return s.FilmStarts().Add(s.Runtime)
}

func (s Screening) ScreenFree() time.Time {
	return cleaning.After(s.Ends())
}

func (s Screening) Listing() string {
	return fmt.Sprintf("%s %s (film starts %s, ends %s)",
		s.Start.Format("15:04"), s.Title, s.FilmStarts().Format("15:04"), s.Ends().Format("15:04"))
}
