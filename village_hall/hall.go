package hall

type Hall struct {
	roomRates  map[string]int
	hirings    []Hiring
	barStock   map[string]int
	barPrices  map[string]int
	barTakings int
	keyHolders map[int]string
	repairs    []Repair
}

func New() *Hall {
	return &Hall{
		roomRates:  map[string]int{},
		barStock:   map[string]int{},
		barPrices:  map[string]int{},
		keyHolders: map[int]string{},
	}
}
