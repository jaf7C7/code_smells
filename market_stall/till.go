package stall

import (
	"errors"
	"fmt"
)

var ErrDeclined = errors.New("card declined")

type Till struct {
	reader  any
	takings int
}

func NewTill(reader any) *Till {
	return &Till{reader: reader}
}

func (t *Till) Sell(pence int) error {
	switch r := t.reader.(type) {
	case *ChipAndPin:
		if !r.Charge(pence) {
			return ErrDeclined
		}
	case *Contactless:
		if err := r.Pay(float64(pence) / 100); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown card reader %T", t.reader)
	}
	t.takings += pence
	return nil
}

func (t *Till) Takings() int {
	return t.takings
}
