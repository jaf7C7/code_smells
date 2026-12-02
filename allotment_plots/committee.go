package allotments

import "slices"

func Evict(plot int) {
	delete(Tenants, plot)
}

func Prioritise(name string) {
	WaitingList = slices.DeleteFunc(WaitingList, func(waiting string) bool { return waiting == name })
	WaitingList = append([]string{name}, WaitingList...)
}
