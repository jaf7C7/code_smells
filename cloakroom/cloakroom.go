package cloakroom

import "fmt"

type Cloakroom struct {
	pegs       map[int]string
	nextTicket int
	capacity   int
}

func New(capacity int) *Cloakroom {
	return &Cloakroom{pegs: map[int]string{}, nextTicket: 1, capacity: capacity}
}

func (c *Cloakroom) Hang(item string) (int, error) {
	if len(c.pegs) >= c.capacity {
		return 0, fmt.Errorf("cannot take %s: all %d pegs are full", item, c.capacity)
	}
	ticket := c.nextTicket
	c.nextTicket++
	c.pegs[ticket] = item
	return ticket, nil
}

func (c *Cloakroom) Item(ticket int) (string, bool) {
	item, ok := c.pegs[ticket]
	if ok {
		delete(c.pegs, ticket)
	}
	return item, ok
}

func (c *Cloakroom) FreePegs() int {
	return c.capacity - len(c.pegs)
}

func Collect(c *Cloakroom, ticket int) (string, error) {
	item, ok := c.Item(ticket)
	if !ok {
		return "", fmt.Errorf("ticket %d: nothing on that peg", ticket)
	}
	return item, nil
}
