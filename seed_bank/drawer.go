package seeds

type Drawer struct {
	label    string
	capacity int
	packets  map[string]int
}

func NewDrawer(label string, capacity int) *Drawer {
	return &Drawer{label: label, capacity: capacity, packets: map[string]int{}}
}

func (d *Drawer) Label() string {
	return d.label
}
