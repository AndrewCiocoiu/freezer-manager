package freezer

import "uuid"

type Occupant struct {
	id    uuid.UUID
	name  string
	items []*Item
}

func (o *Occupant) ID() uuid.UUID { return o.id }

func (o *Occupant) Name() string {
	return o.name
}

func (o *Occupant) NrOfItems() int {
	return len(o.items)
}

func (o *Occupant) TotalOccupiedVolume() int {
	total := 0
	for _, v := range o.items {
		total += v.Volume()
	}
	return total
}

func (o *Occupant) PercentageOfOccupiedVolume() float64 {
	total := 0.0
	for _, v := range o.items {
		total += v.PercentageOfOccupiedVolume()
	}
	return total
}

func (o *Occupant) Items() []Item {
	var items []Item
	for _, v := range o.items {
		items = append(items, *v)
	}

	return items
}
