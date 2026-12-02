package prints

import (
	"fmt"
	"slices"
)

var pricePence = map[string]int{
	"6x4":  15,
	"7x5":  40,
	"10x8": 150,
}

type Print struct {
	Photo string
	Size  string
}

type Receipt struct {
	Photo string
	Pence int
}

type Options struct {
	Finish   string
	Border   bool
	Priority int
}

type Printer interface {
	Print(p Print, opts Options) (Receipt, error)
}

type LabPrinter struct {
	queue []string
}

func (l *LabPrinter) Print(p Print, opts Options) (Receipt, error) {
	pence, ok := pricePence[p.Size]
	if !ok {
		return Receipt{}, fmt.Errorf("%s: no such print size %q", p.Photo, p.Size)
	}
	l.queue = append(l.queue, p.Photo+" "+p.Size)
	return Receipt{Photo: p.Photo, Pence: pence}, nil
}

func (l *LabPrinter) Queue() []string {
	return slices.Clone(l.queue)
}

type Order[T any] struct {
	Customer string
	Items    []T
}

func Submit[T any](printer Printer, order Order[T], toPrint func(T) Print, opts ...Options) (int, error) {
	var options Options
	if len(opts) > 0 {
		options = opts[0]
	}
	total := 0
	for _, item := range order.Items {
		receipt, err := printer.Print(toPrint(item), options)
		if err != nil {
			return 0, fmt.Errorf("order for %s: %w", order.Customer, err)
		}
		total += receipt.Pence
	}
	return total, nil
}
