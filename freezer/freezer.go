package freezer

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Freezer struct {
	width     int
	depth     int
	height    int
	items     []*Item
	occupants []*occupant
}

type ReadOnlyFreezer interface {
	Volume() int
	Items() []ReadOnlyItem
	NrOfItems() int
	OccupiedVolume() int
	FreeVolume() int
	PercentageOfOccupiedVolume() float64
	PercentageOfFreeVolume() float64
}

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

func (f *Freezer) Items() []ReadOnlyItem {
	var items []ReadOnlyItem
	for _, v := range f.items {
		items = append(items, v)
	}

	return items
}

func New(width, depth, height int) (*Freezer, error) {
	if width <= 0 || depth <= 0 || height <= 0 {
		return nil, errors.New("freezer params must be positive integers")
	}

	f := Freezer{width: width, depth: depth, height: height}

	return &f, nil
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

func (f *Freezer) AddOccupant(name string) error {
	exists := slices.ContainsFunc(f.occupants, func(o *occupant) bool {
		return strings.EqualFold(name, o.name)
	})

	if exists {
		return fmt.Errorf("occupant of name: %s already exists in this freezer", name)
	}

	if name == "" {
		return fmt.Errorf("cannot have empty name")
	}

	o := &occupant{name: name}

	f.occupants = append(f.occupants, o)

	return nil
}

func (f *Freezer) AddItem(name string, width, depth, height int, occupantName string) error {
	oIdx := slices.IndexFunc(f.occupants, func(o *occupant) bool {
		return strings.EqualFold(occupantName, o.name)
	})

	if oIdx == -1 {
		return fmt.Errorf("couldnt add item: %s. Invalid occupant name: %s (not part of freezer)", name, occupantName)
	}

	occupanat := f.occupants[oIdx]

	newItem := &Item{name: name, width: width, depth: depth, height: height, freezer: f, owner: occupanat}

	if allowed, errorMessage := isOccupantAllowedToAddItem(newItem, occupanat, f); allowed {
		expiryDate := calculateExpiryDateOfItem(newItem, occupanat, f)

		newItem.expiryDate = expiryDate

		f.items = append(f.items, newItem)
		occupanat.items = append(occupanat.items, newItem)

	} else {
		return fmt.Errorf("%s", errorMessage)
	}

	return nil
}
