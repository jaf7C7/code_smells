package home

import (
	"errors"
	"fmt"
)

func Dim(appliances []Appliance, percent int) error {
	for _, a := range appliances {
		err := a.SetBrightness(percent)
		if errors.Is(err, ErrNotSupported) {
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func AllOff(appliances []Appliance) {
	for _, a := range appliances {
		a.TurnOff()
	}
}

func Status(appliances []Appliance) []string {
	var lines []string
	for _, a := range appliances {
		switch {
		case !a.IsOn():
			lines = append(lines, a.Name()+": off")
		case isPlug(a):
			lines = append(lines, a.Name()+": on")
		default:
			lines = append(lines, fmt.Sprintf("%s: on at %d%%", a.Name(), a.Brightness()))
		}
	}
	return lines
}

func isPlug(a Appliance) bool {
	_, ok := a.(*Plug)
	return ok
}
