package home

import (
	"errors"
	"fmt"
)

var ErrNotSupported = errors.New("not supported")

type Appliance interface {
	Name() string
	TurnOn()
	TurnOff()
	IsOn() bool
	SetBrightness(percent int) error
	Brightness() int
}

type Device struct {
	name       string
	on         bool
	brightness int
}

func (d *Device) Name() string { return d.name }

func (d *Device) TurnOn() { d.on = true }

func (d *Device) TurnOff() { d.on = false }

func (d *Device) IsOn() bool { return d.on }

func (d *Device) SetBrightness(percent int) error {
	if percent < 0 || percent > 100 {
		return fmt.Errorf("%s: brightness %d%% is out of range", d.name, percent)
	}
	d.brightness = percent
	return nil
}

func (d *Device) Brightness() int { return d.brightness }
