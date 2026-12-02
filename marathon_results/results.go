package results

import "time"

type Runner struct {
	Bib  int
	Name string
	Club string
	Time time.Duration
}

func FindByBib(runners []Runner, bib int) (Runner, bool) {
	for i := 0; i < len(runners); i++ {
		if runners[i].Bib == bib {
			return runners[i], true
		}
	}
	return Runner{}, false
}

func Ranked(runners []Runner) []Runner {
	ranked := make([]Runner, len(runners))
	copy(ranked, runners)
	for i := 1; i < len(ranked); i++ {
		for j := i; j > 0 && ranked[j].Time < ranked[j-1].Time; j-- {
			ranked[j], ranked[j-1] = ranked[j-1], ranked[j]
		}
	}
	return ranked
}

func Winner(runners []Runner) Runner {
	winner := runners[0]
	for _, r := range runners[1:] {
		if r.Time < winner.Time {
			winner = r
		}
	}
	return winner
}

func Clubs(runners []Runner) []string {
	seen := map[string]bool{}
	for _, r := range runners {
		seen[r.Club] = true
	}
	var clubs []string
	for club := range seen {
		clubs = append(clubs, club)
	}
	for i := 0; i < len(clubs); i++ {
		for j := i + 1; j < len(clubs); j++ {
			if clubs[j] < clubs[i] {
				clubs[i], clubs[j] = clubs[j], clubs[i]
			}
		}
	}
	return clubs
}

func ClubEntered(runners []Runner, club string) bool {
	for _, r := range runners {
		if r.Club == club {
			return true
		}
	}
	return false
}
