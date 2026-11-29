package freezer

type occupant struct {
	name                       string
	nrOfItems                  int
	totalOccupiedVolume        int
	percentageOfOccupiedVolume float32
	items                      []*item
}
