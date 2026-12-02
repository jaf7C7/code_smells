package passes

import (
	"fmt"
	"strings"
)

type Kind int

const (
	Day Kind = iota
	Week
	Season
)

type Pass struct {
	Holder string
	Kind   Kind
	Child  bool
}

func (p Pass) Price() int {
	var pence int
	switch p.Kind {
	case Day:
		pence = 5500
	case Week:
		pence = 29000
	case Season:
		pence = 79000
	default:
		panic(fmt.Sprintf("unknown pass kind %d", p.Kind))
	}
	if p.Child {
		return pence / 2
	}
	return pence
}

func (p Pass) DaysValid() int {
	switch p.Kind {
	case Day:
		return 1
	case Week:
		return 6
	case Season:
		return 120
	default:
		panic(fmt.Sprintf("unknown pass kind %d", p.Kind))
	}
}

func (p Pass) Areas() []string {
	switch p.Kind {
	case Day, Week:
		return []string{"nursery slopes", "main bowl"}
	case Season:
		return []string{"nursery slopes", "main bowl", "glacier"}
	default:
		panic(fmt.Sprintf("unknown pass kind %d", p.Kind))
	}
}

func (k Kind) String() string {
	switch k {
	case Day:
		return "day"
	case Week:
		return "week"
	case Season:
		return "season"
	default:
		panic(fmt.Sprintf("unknown pass kind %d", k))
	}
}

func (p Pass) Summary() string {
	return fmt.Sprintf("%s: %v pass, £%d.%02d, %d days, %s",
		p.Holder, p.Kind, p.Price()/100, p.Price()%100, p.DaysValid(), strings.Join(p.Areas(), " and "))
}
