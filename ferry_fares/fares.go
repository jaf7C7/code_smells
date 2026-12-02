package ferry

import "time"

const (
	footAdultPence          = 850
	footChildPence          = 425
	vehiclePence            = 3200
	vehicleAdultPence       = 600
	vehicleChildPence       = 300
	weekendSurchargePercent = 25
	groupSize               = 6
	groupDiscountPercent    = 10
)

type Crossing struct {
	Adults   int
	Children int
	Departs  time.Time
}

func FootPassengerFare(c Crossing) int {
	fare := c.Adults*footAdultPence + c.Children*footChildPence
	if day := c.Departs.Weekday(); day == time.Saturday || day == time.Sunday {
		fare += fare * weekendSurchargePercent / 100
	}
	if c.Adults+c.Children >= groupSize {
		fare -= fare * groupDiscountPercent / 100
	}
	return fare
}

func VehicleFare(c Crossing) int {
	fare := vehiclePence + c.Adults*vehicleAdultPence + c.Children*vehicleChildPence
	if day := c.Departs.Weekday(); day == time.Saturday || day == time.Sunday {
		fare += fare * weekendSurchargePercent / 100
	}
	if c.Adults+c.Children >= groupSize {
		fare -= fare * groupDiscountPercent / 100
	}
	return fare
}
