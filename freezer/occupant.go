package freezer

import "uuid"

type occupant struct {
	id    uuid.UUID
	name  string
	items []*Item
}

type ReadOnlyOccupant interface {
	Name() string
	NrOfItems() int
	Items() []ReadOnlyItem
	TotalOccupiedVolume() int
	PercentageOfOccupiedVolume() float64
	ID() uuid.UUID
}

func (o *occupant) ID() uuid.UUID { return o.id }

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

func (o *occupant) Items() []ReadOnlyItem {
	var items []ReadOnlyItem
	for _, v := range o.items {
		items = append(items, v)
	}

	return items
}
