package home

import "fmt"

type Plug struct {
	Device
}

func NewPlug(name string) *Plug {
	return &Plug{Device{name: name}}
}

func (p *Plug) SetBrightness(percent int) error {
	return fmt.Errorf("%s: %w", p.name, ErrNotSupported)
}

func (p *Plug) Brightness() int {
	return 0
}
