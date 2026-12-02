package splitter

import (
	"errors"
	"fmt"
	"slices"
)

const maxServicePercent = 20

type Bill struct {
	diners         []string
	servicePercent int
	shared         int
	own            map[string]int
}

func NewBill(servicePercent int, diners ...string) (*Bill, error) {
	if len(diners) == 0 {
		return nil, errors.New("a bill needs at least one diner")
	}
	if servicePercent < 0 || servicePercent > maxServicePercent {
		return nil, fmt.Errorf("service of %d%% is outside 0-%d%%", servicePercent, maxServicePercent)
	}
	return &Bill{diners: diners, servicePercent: servicePercent, own: map[string]int{}}, nil
}

func (b *Bill) AddShared(pence int) {
	b.shared += pence
}

func (b *Bill) AddFor(diner string, pence int) error {
	if !slices.Contains(b.diners, diner) {
		return fmt.Errorf("%s is not at this table", diner)
	}
	b.own[diner] += pence
	return nil
}

func (b *Bill) Shares() map[string]int {
	each, leftover := b.shared/len(b.diners), b.shared%len(b.diners)
	shares := map[string]int{}
	for i, diner := range b.diners {
		share := each + b.own[diner]
		if i < leftover {
			share++
		}
		shares[diner] = b.withService(share)
	}
	return shares
}

func (b *Bill) Total() int {
	total := 0
	for _, share := range b.Shares() {
		total += share
	}
	return total
}

func (b *Bill) withService(pence int) int {
	return (pence*(100+b.servicePercent) + 50) / 100
}
