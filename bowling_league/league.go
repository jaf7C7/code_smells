package league

const (
	handicapBasis   = 220
	handicapPercent = 90
	gamesAveraged   = 9
	minimumGames    = 3
	seriesBonus     = 2
)

type Side struct {
	Games    []int
	Handicap int
}

func Handicap(games []int) int {
	// only the most recent games count, so take the last nine (or all
	// of them, if there are fewer)
	recent := games
	if len(recent) > gamesAveraged {
		recent = recent[len(recent)-gamesAveraged:]
	}

	// bowlers who haven't played enough games yet don't get a handicap
	if len(recent) < minimumGames {
		return 0
	}

	// work out the average, rounding down
	sum := 0
	for _, g := range recent {
		sum += g
	}
	avg := sum / len(recent)

	// the handicap is 90% of the gap between the average and the basis
	// score, rounded down. Bowlers who average more than the basis get
	// nothing rather than a negative handicap
	gap := handicapBasis - avg
	if gap < 0 {
		return 0
	}
	return gap * handicapPercent / 100
}

func MatchPoints(home, away Side) (int, int) {
	hp, ap := 0, 0 // points
	ht, at := 0, 0 // series totals, including handicap

	// a point for each game won, comparing scores with the handicap
	// added. A drawn game scores nothing
	for i := range home.Games {
		h := home.Games[i] + home.Handicap
		a := away.Games[i] + away.Handicap
		if h > a {
			hp++
		} else if a > h {
			ap++
		}
		ht += h
		at += a
	}

	// two extra points for the higher series total (handicap included)
	if ht > at {
		hp += seriesBonus
	} else if at > ht {
		ap += seriesBonus
	}
	return hp, ap
}
