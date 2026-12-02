package weather

import (
	"fmt"
	"math"
)

var beaufortLimitsKph = []float64{1, 6, 12, 20, 29, 39, 50, 62}

type Reading struct {
	TempC   float64
	WindKph float64
	RainMm  float64
}

type Summary struct {
	Count       int
	MinTempC    float64
	MaxTempC    float64
	MeanTempC   float64
	TotalRainMm float64
	WetHours    int
}

func Beaufort(windKph float64) int {
	for force, limit := range beaufortLimitsKph {
		if windKph < limit {
			return force
		}
	}
	return len(beaufortLimitsKph)
}

func Summarise(readings []Reading) Summary {
	s := Summary{Count: len(readings), MinTempC: math.Inf(1), MaxTempC: math.Inf(-1)}
	total := 0.0
	for _, r := range readings {
		s.MinTempC = min(s.MinTempC, r.TempC)
		s.MaxTempC = max(s.MaxTempC, r.TempC)
		total += r.TempC
		s.TotalRainMm += r.RainMm
		if r.RainMm > 0 {
			s.WetHours++
		}
	}
	s.MeanTempC = math.Round(total/float64(len(readings))*10) / 10
	return s
}

func Describe(r Reading) string {
	rain := "dry"
	if r.RainMm > 0 {
		rain = fmt.Sprintf("rain %.1fmm", r.RainMm)
	}
	return fmt.Sprintf("%.1f°C, force %d, %s", r.TempC, Beaufort(r.WindKph), rain)
}
