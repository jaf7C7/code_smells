package tank

import "fmt"

type Reading struct {
	TempC float64
	PH    float64
}

type Range struct {
	Low, High float64
}

func (r Range) Contains(v float64) bool {
	return v >= r.Low && v <= r.High
}

type WaterMonitor struct {
	readings []Reading
}

func NewWaterMonitor() *WaterMonitor {
	return &WaterMonitor{}
}

func (m *WaterMonitor) Record(r Reading) {
	m.readings = append(m.readings, r)
}

func (m *WaterMonitor) Latest() (Reading, bool) {
	if len(m.readings) == 0 {
		return Reading{}, false
	}
	return m.readings[len(m.readings)-1], true
}

func (m *WaterMonitor) AverageTemp() float64 {
	if len(m.readings) == 0 {
		return 0
	}
	total := 0.0
	for _, r := range m.readings {
		total += r.TempC
	}
	return total / float64(len(m.readings))
}

func (m *WaterMonitor) Alerts(temp, ph Range) []string {
	latest, ok := m.Latest()
	if !ok {
		return nil
	}
	var alerts []string
	if !temp.Contains(latest.TempC) {
		alerts = append(alerts, fmt.Sprintf("temperature %.1f°C outside %.1f-%.1f", latest.TempC, temp.Low, temp.High))
	}
	if !ph.Contains(latest.PH) {
		alerts = append(alerts, fmt.Sprintf("pH %.1f outside %.1f-%.1f", latest.PH, ph.Low, ph.High))
	}
	return alerts
}
