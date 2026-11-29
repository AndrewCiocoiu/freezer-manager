package freezer

import "errors"

type occupant struct {
	name                       string
	nrOfItems                  int
	totalOccupiedVolume        int
	percentageOfOccupiedVolume float32
	items                      []*item
}

func newOccupant(name string) (*occupant, error) {
	if name == "" {
		return nil, errors.New("Occupant name cannot be empty.")
	}

	return &occupant{name: name, nrOfItems: 0, totalOccupiedVolume: 0, percentageOfOccupiedVolume: 0.0}, nil
}
