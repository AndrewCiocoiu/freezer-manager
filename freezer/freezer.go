package freezer

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type freezer struct {
	width                      int
	depth                      int
	height                     int
	volume                     int
	occupiedVolume             int
	freeVolume                 int
	percentageOfOccupiedVolume float64
	percentageOfFreeVolume     float64
	nrOfItems                  int
	items                      []*item
	occupants                  []*occupant
}

func New(width, depth, height int) (*freezer, error) {
	if width <= 0 || depth <= 0 || height <= 0 {
		return nil, errors.New("All freezer params must be positive integers.")
	}

	f := freezer{width: width, depth: depth, height: height}
	volume := width * depth * height

	f.volume = volume
	f.occupiedVolume = 0
	f.freeVolume = volume
	f.percentageOfFreeVolume = 100.0
	f.percentageOfOccupiedVolume = 0.0

	return &f, nil
}

func (f freezer) GetInfo() {
	fmt.Printf("Information about your freezer: \n----------\nWidth: %dcm\nDepth: %dcm\nHeight: %dcm\nVolume: %dcm^3\nOccupied: %.1f%%\nFree: %.1f%%\n",
		f.width, f.depth, f.height, f.volume, f.percentageOfOccupiedVolume, f.percentageOfFreeVolume)
	if len(f.occupants) > 0 {
		fmt.Printf("Occupants: ")
		for i, o := range f.occupants {
			if i != len(f.occupants)-1 {
				fmt.Printf("%s, ", o.name)
			} else {
				fmt.Printf("%s\n", o.name)
			}
		}
	}
}

func (f *freezer) AddOccupant(name string) error {
	exists := slices.ContainsFunc(f.occupants, func(o *occupant) bool {
		return strings.EqualFold(name, o.name)
	})

	if exists {
		return fmt.Errorf("Occupant of name: %s already exists in this freezer.", name)
	}

	if name == "" {
		return fmt.Errorf("Cannot have empty name.")
	}

	o := &occupant{name: name, nrOfItems: 0, totalOccupiedVolume: 0, percentageOfOccupiedVolume: 0.0}

	f.occupants = append(f.occupants, o)

	fmt.Printf("Occupant %s added to the freezer.\n", name)
	return nil
}

func (f *freezer) AddItem(name string, width, depth, height int, occupantName string) error {
	oIdx := slices.IndexFunc(f.occupants, func(o *occupant) bool {
		return strings.EqualFold(occupantName, o.name)
	})

	if oIdx == -1 {
		return fmt.Errorf("Couldnt add item: %s. Invalid occupant name: %s (not part of freezer)", name, occupantName)
	}

	occupanat := f.occupants[oIdx]
	volume := height * depth * width
	percentageOfOccupiedVolume := (float64(volume) / float64(f.volume)) * 100

	newItem := &item{name: name, width: width, depth: depth, height: height, volume: volume, owner: occupanat, percentageOfOccupiedVolume: percentageOfOccupiedVolume}

	if allowed, errorMessage := isOccupantAllowedToAddItem(newItem, occupanat, f); allowed {
		expiryDate := calculateExpiryDateOfItem(newItem, occupanat, f)

		newItem.expiryDate = expiryDate

		f.items = append(f.items, newItem)
		f.nrOfItems += 1
		f.percentageOfFreeVolume -= newItem.percentageOfOccupiedVolume
		f.percentageOfOccupiedVolume += newItem.percentageOfOccupiedVolume
		f.occupiedVolume += newItem.volume
		occupanat.items = append(occupanat.items, newItem)
		occupanat.nrOfItems += 1
		occupanat.totalOccupiedVolume += newItem.volume
		occupanat.percentageOfOccupiedVolume += newItem.percentageOfOccupiedVolume

	} else {
		return fmt.Errorf("%s", errorMessage)
	}

	return nil
}
