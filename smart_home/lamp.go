package home

type Lamp struct {
	Device
}

func NewLamp(name string) *Lamp {
	return &Lamp{Device{name: name, brightness: 100}}
}
