package seeds

import (
	"fmt"
	"maps"
	"slices"
)

type Ledger struct {
	entries []string
}

func (l *Ledger) Deposit(d *Drawer, variety string, packets int) error {
	stored := 0
	for _, n := range d.packets {
		stored += n
	}
	if stored+packets > d.capacity {
		return fmt.Errorf("drawer %s has room for %d more packets", d.label, d.capacity-stored)
	}
	d.packets[variety] += packets
	l.entries = append(l.entries, fmt.Sprintf("deposited %d %s in %s", packets, variety, d.label))
	return nil
}

func (l *Ledger) Withdraw(d *Drawer, variety string, packets int) error {
	available := d.packets[variety]
	if available < packets {
		return fmt.Errorf("only %d %s in drawer %s", available, variety, d.label)
	}
	if available == packets {
		delete(d.packets, variety)
	} else {
		d.packets[variety] = available - packets
	}
	l.entries = append(l.entries, fmt.Sprintf("withdrew %d %s from %s", packets, variety, d.label))
	return nil
}

func (l *Ledger) Entries() []string {
	return slices.Clone(l.entries)
}

func Contents(d *Drawer) []string {
	var lines []string
	for _, variety := range slices.Sorted(maps.Keys(d.packets)) {
		lines = append(lines, fmt.Sprintf("%s: %d", variety, d.packets[variety]))
	}
	return lines
}
