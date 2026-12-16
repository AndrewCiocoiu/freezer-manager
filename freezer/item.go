package freezer

import (
	"time"
	"uuid"
)

type Item struct {
	id         uuid.UUID
	name       string
	width      int
	depth      int
	height     int
	freezer    *Freezer
	owner      *occupant
	expiryDate time.Time
}

type ReadOnlyItem interface {
	Name() string
	Volume() int
	PercentageOfOccupiedVolume() float64
	ExpiryDate() time.Time
	Owner() ReadOnlyOccupant
	Id() uuid.UUID
}

func (i *Item) Id() uuid.UUID { return i.id }

func (i *Item) Name() string {
	return i.name
}

func (i *Item) Volume() int {
	return i.depth * i.height * i.width
}

func (i *Item) PercentageOfOccupiedVolume() float64 {
	return (float64(i.Volume()) / float64(i.freezer.Volume())) * 100
}

func (i *Item) ExpiryDate() time.Time {
	return i.expiryDate
}

func (i *Item) Owner() ReadOnlyOccupant {
	return i.owner
}

// If not allowed should also return a reason why occupant is not allowed to add item to freezer
func isOccupantAllowedToAddItem(i ReadOnlyItem, o ReadOnlyOccupant, f ReadOnlyFreezer) (bool, string) {
	if i.Volume() <= f.FreeVolume() {
		return true, ""
	} else {
		return false, "Not enough freezer capacity left."
	}
}

func calculateExpiryDateOfItem(i ReadOnlyItem, o ReadOnlyOccupant, f ReadOnlyFreezer) time.Time {
	return time.Now().Add(time.Hour * 24 * 14)
}
