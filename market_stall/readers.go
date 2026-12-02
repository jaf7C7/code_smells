package stall

import (
	"errors"
	"fmt"
	"slices"
)

type ChipAndPin struct {
	charged []int
}

func (c *ChipAndPin) Charge(pence int) bool {
	if pence <= 0 {
		return false
	}
	c.charged = append(c.charged, pence)
	return true
}

func (c *ChipAndPin) Charged() []int {
	return slices.Clone(c.charged)
}

var ErrOverLimit = errors.New("over the contactless limit")

type Contactless struct {
	LimitPounds float64
	payments    []float64
}

func (t *Contactless) Pay(pounds float64) error {
	if pounds > t.LimitPounds {
		return fmt.Errorf("£%.2f: %w", pounds, ErrOverLimit)
	}
	t.payments = append(t.payments, pounds)
	return nil
}

func (t *Contactless) Payments() []float64 {
	return slices.Clone(t.payments)
}
