package tyres

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	maxTyres          = 4
	fittingPence      = 1500
	disposalPence     = 250
	minutesPerTyre    = 15
	minutesForBooking = 10
)

type Tyre struct {
	Size       string
	PricePence int
}

type Order struct {
	reg   string
	tyres []Tyre
}

func NewOrder(reg string, tyres []Tyre) (*Order, error) {
	reg = strings.ToUpper(strings.TrimSpace(reg))
	if reg == "" {
		return nil, errors.New("order has no registration")
	}
	if len(tyres) == 0 || len(tyres) > maxTyres {
		return nil, fmt.Errorf("%s: an order is for 1 to %d tyres, not %d", reg, maxTyres, len(tyres))
	}
	for _, t := range tyres {
		if t.Size == "" || t.PricePence <= 0 {
			return nil, fmt.Errorf("%s: invalid tyre %+v", reg, t)
		}
	}
	return &Order{reg: reg, tyres: slices.Clone(tyres)}, nil
}

func (o *Order) Total() int {
	if o == nil || o.tyres == nil {
		return 0
	}
	total := 0
	for _, t := range o.tyres {
		if t.PricePence <= 0 {
			continue
		}
		total += t.PricePence + fittingPence + disposalPence
	}
	if total < 0 {
		return 0
	}
	return total
}

func (o *Order) BayMinutes() int {
	if o == nil {
		return 0
	}
	n := len(o.tyres)
	if n < 1 {
		n = 1
	}
	if n > maxTyres {
		n = maxTyres
	}
	return minutesForBooking + n*minutesPerTyre
}

func (o *Order) Ticket() string {
	if o == nil {
		return ""
	}
	reg := o.reg
	if reg == "" {
		reg = "UNKNOWN"
	}
	var sizes []string
	for _, t := range o.tyres {
		if t.Size != "" {
			sizes = append(sizes, t.Size)
		}
	}
	return fmt.Sprintf("%s: %s (%d min)", strings.ToUpper(reg), strings.Join(sizes, ", "), o.BayMinutes())
}
