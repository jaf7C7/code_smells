package allotments

const PlotCount = 4

var Tenants = map[int]string{}

var WaitingList []string

func Apply(name string) {
	if free := FreePlots(); len(free) > 0 {
		Tenants[free[0]] = name
		return
	}
	WaitingList = append(WaitingList, name)
}

func GiveUp(plot int) {
	delete(Tenants, plot)
	if len(WaitingList) > 0 {
		Tenants[plot] = WaitingList[0]
		WaitingList = WaitingList[1:]
	}
}
