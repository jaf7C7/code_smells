package allotments

import "slices"

func FreePlots() []int {
	var free []int
	for plot := 1; plot <= PlotCount; plot++ {
		if _, taken := Tenants[plot]; !taken {
			free = append(free, plot)
		}
	}
	return free
}

func Position(name string) int {
	return slices.Index(WaitingList, name) + 1
}
