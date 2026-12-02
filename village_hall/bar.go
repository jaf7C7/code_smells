package hall

import "fmt"

func (h *Hall) StockBar(drink string, servings, pricePence int) {
	h.barStock[drink] += servings
	h.barPrices[drink] = pricePence
}

func (h *Hall) Serve(drink string) error {
	if h.barStock[drink] == 0 {
		return fmt.Errorf("the bar has run out of %s", drink)
	}
	h.barStock[drink]--
	h.barTakings += h.barPrices[drink]
	return nil
}

func (h *Hall) BarTakings() int {
	return h.barTakings
}
