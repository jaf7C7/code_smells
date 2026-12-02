package tank

type Aquarium struct {
	monitor *WaterMonitor
}

func NewAquarium() *Aquarium {
	return &Aquarium{monitor: NewWaterMonitor()}
}

func (a *Aquarium) Record(r Reading) {
	a.monitor.Record(r)
}

func (a *Aquarium) Latest() (Reading, bool) {
	return a.monitor.Latest()
}

func (a *Aquarium) AverageTemp() float64 {
	return a.monitor.AverageTemp()
}

func (a *Aquarium) Alerts(temp, ph Range) []string {
	return a.monitor.Alerts(temp, ph)
}
