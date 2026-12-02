package club

import "time"

const veteranYears = 10

func Renew(m *Member, today time.Time) {
	start := m.PaidUntil
	if start.Before(today) {
		start = today
	}
	m.PaidUntil = start.AddDate(1, 0, 0)
}

func Lapsed(members []Member, today time.Time) []string {
	var names []string
	for _, m := range members {
		if m.PaidUntil.Before(today) {
			names = append(names, m.Name)
		}
	}
	return names
}

func IsVeteran(m Member, today time.Time) bool {
	return !m.Joined.AddDate(veteranYears, 0, 0).After(today)
}
