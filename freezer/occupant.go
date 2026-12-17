package freezer

import "uuid"

type Occupant struct {
	id      uuid.UUID
	freezer *Freezer
	name    string
}

func (o *Occupant) ID() uuid.UUID { return o.id }

func (o *Occupant) Name() string {
	return o.name
}

func (o *Occupant) Items() []Item {
	var items []Item
	for _, i := range o.freezer.items {
		if i.ownerId == o.ID() {
			items = append(items, i)
		}
	}

	return items
}

func (o *Occupant) NrOfItems() int {
	return len(o.Items())
}

func (o *Occupant) TotalOccupiedVolume() int {
	total := 0
	for _, v := range o.Items() {
		total += v.Volume()
	}
	return total
}

func (o *Occupant) PercentageOfOccupiedVolume() float64 {
	total := 0.0
	for _, v := range o.Items() {
		total += v.PercentageOfOccupiedVolume()
	}
	return total
}
