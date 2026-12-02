package shoes

import (
	"fmt"
	"strconv"
	"strings"
)

const euOffset = 34

func parseSize(size string) (system string, number float64, err error) {
	system, digits, found := strings.Cut(size, " ")
	if !found || (system != "UK" && system != "EU") {
		return "", 0, fmt.Errorf("not a shoe size: %q", size)
	}
	number, err = strconv.ParseFloat(digits, 64)
	if err != nil {
		return "", 0, fmt.Errorf("not a shoe size: %q", size)
	}
	return system, number, nil
}

func ukNumber(size string) (float64, error) {
	system, number, err := parseSize(size)
	if err != nil {
		return 0, err
	}
	if system == "EU" {
		return number - euOffset, nil
	}
	return number, nil
}

func Label(size string) (string, error) {
	uk, err := ukNumber(size)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("UK %g / EU %g", uk, uk+euOffset), nil
}

type Shoe struct {
	Model string
	Size  string
	Pairs int
}

type Shop struct {
	stock []Shoe
}

func (s *Shop) Add(model, size string, pairs int) error {
	if _, _, err := parseSize(size); err != nil {
		return err
	}
	s.stock = append(s.stock, Shoe{Model: model, Size: size, Pairs: pairs})
	return nil
}

func (s *Shop) PairsInStock(model, size string) (int, error) {
	wanted, err := ukNumber(size)
	if err != nil {
		return 0, err
	}
	pairs := 0
	for _, shoe := range s.stock {
		stocked, err := ukNumber(shoe.Size)
		if err != nil {
			return 0, err
		}
		if shoe.Model == model && stocked == wanted {
			pairs += shoe.Pairs
		}
	}
	return pairs, nil
}
