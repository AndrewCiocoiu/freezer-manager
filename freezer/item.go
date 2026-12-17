package freezer

import (
	"fmt"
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
	ownerId    uuid.UUID
	expiryDate time.Time
}

func (i *Item) ID() uuid.UUID { return i.id }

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

func (i *Item) OwnerID() uuid.UUID { return i.ownerId }

func (i *Item) Owner() (Occupant, error) {
	var owner Occupant
	found := false

	for _, o := range i.freezer.occupants {
		if o.ID() == i.ownerId {
			owner = o
			found = true
			break
		}
	}

	if !found {
		return Occupant{}, fmt.Errorf("no owner of id: %v found in freezer", i.ownerId)
	}

	return owner, nil
}

// If not allowed should also return a reason why occupant is not allowed to add item to freezer
func isOccupantAllowedToAddItem(i Item, o Occupant, f Freezer) (bool, string) {
	if i.Volume() <= f.FreeVolume() {
		return true, ""
	} else {
		return false, "Not enough freezer capacity left."
	}
}

func calculateExpiryDateOfItem(i Item, o Occupant, f Freezer) time.Time {
	return time.Now().Add(time.Hour * 24 * 14)
}
