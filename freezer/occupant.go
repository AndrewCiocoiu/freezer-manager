package freezer

type occupant struct {
	name  string
	items []*Item
}

func (o *occupant) Name() string {
	return o.name
}

func (o *occupant) NrOfItems() int {
	return len(o.items)
}

func (o *occupant) TotalOccupiedVolume() int {
	total := 0
	for _, v := range o.items {
		total += v.Volume()
	}
	return total
}

func (o *occupant) PercentageOfOccupiedVolume() float64 {
	total := 0.0
	for _, v := range o.items {
		total += v.PercentageOfOccupiedVolume()
	}
	return total
}
