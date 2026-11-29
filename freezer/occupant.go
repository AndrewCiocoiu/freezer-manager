package freezer

type occupant struct {
	name                       string
	nrOfItems                  int
	totalOccupiedVolume        int
	percentageOfOccupiedVolume float64
	items                      []*item
}
