package waitlist

import "slices"

type Party struct {
	Name string
	Size int
}

type Queue struct {
	Parties []Party
}

func (q *Queue) Add(p Party) {
	q.Parties = append(q.Parties, p)
}

func (q *Queue) Remove(i int) Party {
	p := q.Parties[i]
	q.Parties = slices.Delete(q.Parties, i, i+1)
	return p
}

func (q *Queue) Position(name string) int {
	return slices.IndexFunc(q.Parties, func(p Party) bool { return p.Name == name }) + 1
}
