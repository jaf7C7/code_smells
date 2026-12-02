package moorings

const (
	pencePerMetreNight        = 250
	multihullSurchargePercent = 50
	shorePowerPencePerNight   = 500
	nightsPerWeek             = 7
)

type Visit struct {
	Boat         string
	LengthMetres int
	Multihull    bool
	ShorePower   bool
	Nights       int
}

func (v *Visit) Extend(nights int) {
	v.Nights += nights
}

type Harbour struct {
	VATPercent int
}

func (h Harbour) Fee(v Visit) int {
	perNight := v.LengthMetres * pencePerMetreNight
	if v.Multihull {
		perNight += perNight * multihullSurchargePercent / 100
	}
	if v.ShorePower {
		perNight += shorePowerPencePerNight
	}
	chargedNights := v.Nights - v.Nights/nightsPerWeek
	fee := perNight * chargedNights
	return fee + fee*h.VATPercent/100
}
