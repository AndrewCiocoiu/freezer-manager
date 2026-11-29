package freezer

import (
	"errors"
	"fmt"
	"slices"
)

type freezer struct {
	width                      int
	depth                      int
	height                     int
	volume                     int
	occupiedVolume             int
	freeVolume                 int
	percentageOfOccupiedVolume float32
	percentageOfFreeVolume     float32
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
		return name == o.name
	})

	if exists {
		return fmt.Errorf("Occupant of name: %s already exists in this freezer.", name)
	}

	o, err := newOccupant(name)
	if err != nil {
		return err
	}

	f.occupants = append(f.occupants, o)

	fmt.Printf("Occupant %s added to the freezer.\n", name)
	return nil
}
