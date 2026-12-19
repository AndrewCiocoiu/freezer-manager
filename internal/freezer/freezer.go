package freezer

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"uuid"
)

type Freezer struct {
	id        uuid.UUID
	width     int
	depth     int
	height    int
	items     []Item
	occupants []Occupant
	now       func() time.Time
}

func NewFreezer(width, depth, height int) (*Freezer, error) {
	if width <= 0 || depth <= 0 || height <= 0 {
		return nil, errors.New("freezer params must be positive integers")
	}

	f := Freezer{width: width, depth: depth, height: height, now: time.Now, id: uuid.NewV4()}

	return &f, nil
}

func RestoreFreezer(width, depth, height int, id uuid.UUID) (*Freezer, error) {
	if width <= 0 || depth <= 0 || height <= 0 {
		return nil, errors.New("freezer params must be positive integers")
	}

	f := Freezer{width: width, depth: depth, height: height, id: id, now: time.Now}

	return &f, nil
}

func (f *Freezer) ID() uuid.UUID { return f.id }

func (f *Freezer) Volume() int {
	return f.depth * f.height * f.width
}

func (f *Freezer) NrOfItems() int {
	return len(f.items)
}

func (f *Freezer) OccupiedVolume() int {
	total := 0
	for _, v := range f.items {
		total += v.Volume()
	}

	return total
}

func (f *Freezer) FreeVolume() int {
	return f.Volume() - f.OccupiedVolume()
}

func (f *Freezer) PercentageOfOccupiedVolume() float64 {
	return (float64(f.OccupiedVolume()) / float64(f.Volume())) * 100
}

func (f *Freezer) PercentageOfFreeVolume() float64 {
	return 100.0 - f.PercentageOfOccupiedVolume()
}

func (f *Freezer) Items() []Item {
	var items []Item
	for _, v := range f.items {
		items = append(items, v)
	}

	return items
}

func (f *Freezer) String() string {
	var b strings.Builder

	fmt.Fprintf(&b, "Information about your freezer: \n----------\nWidth: %dcm\nDepth: %dcm\nHeight: %dcm\nVolume: %dcm^3\nOccupied: %.1f%%\nFree: %.1f%%\n",
		f.width, f.depth, f.height, f.Volume(), f.PercentageOfOccupiedVolume(), f.PercentageOfFreeVolume())
	if len(f.occupants) > 0 {
		fmt.Fprintf(&b, "Occupants: ")
		for i, o := range f.occupants {
			if i != len(f.occupants)-1 {
				fmt.Fprintf(&b, "%s, ", o.name)
			} else {
				fmt.Fprintf(&b, "%s\n", o.name)
			}
		}
	}

	return b.String()
}

func (f *Freezer) AddOccupant(name string) (uuid.UUID, error) {
	exists := slices.ContainsFunc(f.occupants, func(o Occupant) bool {
		return strings.EqualFold(name, o.name)
	})

	if exists {
		return uuid.UUID{}, fmt.Errorf("occupant of name: %s already exists in this freezer", name)
	}

	if name == "" {
		return uuid.UUID{}, fmt.Errorf("cannot have empty name")
	}

	id := uuid.NewV4()
	o := Occupant{name: name, id: id, freezer: f}

	f.occupants = append(f.occupants, o)

	return id, nil
}

func (f *Freezer) RestoreOccupant(name string, id uuid.UUID) (uuid.UUID, error) {
	exists := slices.ContainsFunc(f.occupants, func(o Occupant) bool {
		return strings.EqualFold(name, o.name)
	})

	if exists {
		return uuid.UUID{}, fmt.Errorf("occupant of name: %s already exists in this freezer", name)
	}

	if name == "" {
		return uuid.UUID{}, fmt.Errorf("cannot have empty name")
	}

	o := Occupant{name: name, id: id, freezer: f}

	f.occupants = append(f.occupants, o)

	return id, nil

}

func (f *Freezer) AddItem(name string, width, depth, height int, occupantID uuid.UUID) (uuid.UUID, error) {

	occupantIDX := slices.IndexFunc(f.occupants, func(o Occupant) bool { return o.ID() == occupantID })
	if occupantIDX == -1 {
		return uuid.UUID{}, fmt.Errorf("Couldn't add item: %s. Invalid occupant id: %v (not part of freezer)", name, occupantID)
	}

	occupant := f.occupants[occupantIDX]
	id := uuid.NewV4()

	newItem := Item{name: name, width: width, depth: depth, height: height, freezer: f, ownerId: occupant.ID(), id: id}

	if allowed, errorMessage := isOccupantAllowedToAddItem(newItem, occupant, *f); allowed {
		expiryDate := calculateExpiryDateOfItem(newItem, occupant, *f)

		newItem.expiryDate = expiryDate

		f.items = append(f.items, newItem)

	} else {
		return uuid.UUID{}, fmt.Errorf("%s", errorMessage)
	}

	return id, nil
}

func (f *Freezer) RestoreItem(name string, width, depth, height int, occupantID uuid.UUID, itemID uuid.UUID) (uuid.UUID, error) {
	occupantIDX := slices.IndexFunc(f.occupants, func(o Occupant) bool { return o.ID() == occupantID })
	if occupantIDX == -1 {
		return uuid.UUID{}, fmt.Errorf("Couldn't add item: %s. Invalid occupant id: %v (not part of freezer)", name, occupantID)
	}

	occupant := f.occupants[occupantIDX]

	newItem := Item{name: name, width: width, depth: depth, height: height, freezer: f, ownerId: occupant.ID(), id: itemID}

	if allowed, errorMessage := isOccupantAllowedToAddItem(newItem, occupant, *f); allowed {
		expiryDate := calculateExpiryDateOfItem(newItem, occupant, *f)

		newItem.expiryDate = expiryDate

		f.items = append(f.items, newItem)

	} else {
		return uuid.UUID{}, fmt.Errorf("%s", errorMessage)
	}

	return itemID, nil
}

func (f *Freezer) RemoveItem(id uuid.UUID) (Item, error) {
	itemIDXFreezer := slices.IndexFunc(f.items, func(i Item) bool { return i.id == id })

	if itemIDXFreezer == -1 {
		return Item{}, fmt.Errorf("item with ID: %v, not found in freezer", id)
	}

	item := f.items[itemIDXFreezer]

	f.items = slices.Delete(f.items, itemIDXFreezer, itemIDXFreezer+1)

	return item, nil
}

func (f *Freezer) ShouldBeRemoved() []Item {
	var shouldBeRemoved []Item

	for _, i := range f.Items() {
		if i.expiryDate.Before(f.now()) {
			shouldBeRemoved = append(shouldBeRemoved, i)
		}
	}

	return shouldBeRemoved
}

func (f *Freezer) ItemByID(id uuid.UUID) (Item, error) {
	found := false
	var item Item

	for _, i := range f.items {
		if i.ID() == id {
			found = true
			item = i
			break
		}
	}

	if !found {
		return Item{}, fmt.Errorf("failed to find item with ID: %v in freezer", id)
	}

	return item, nil
}

func (f *Freezer) OccupantByID(id uuid.UUID) (Occupant, error) {
	found := false
	var occupant Occupant

	for _, o := range f.occupants {
		if o.ID() == id {
			found = true
			occupant = o
			break
		}
	}

	if !found {
		return Occupant{}, fmt.Errorf("failed to find occupant with ID: %v in freezer", id)
	}

	return occupant, nil
}

func (f *Freezer) ItemsOfOccupant(id uuid.UUID) ([]Item, error) {
	occupant, err := f.OccupantByID(id)

	if err != nil {
		return []Item{}, fmt.Errorf("%v", err)
	}

	return occupant.Items(), nil
}

func (f *Freezer) SearchItems(searchTerm string) []Item {
	var items []Item

	for _, i := range f.items {
		if strings.Contains(strings.ToLower(i.name), strings.ToLower(searchTerm)) {
			items = append(items, i)
		}
	}

	return items
}
