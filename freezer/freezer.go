package freezer

import "fmt"

type freezer struct {
	width                      int
	depth                      int
	height                     int
	totalVolume                int
	occupiedVolume             int
	freeVolume                 int
	percentageOfOccupiedVolume float32
	percentageOfFreeVolume     float32
	items                      []*item
	occupants                  []*occupant
}

func New(width, depth, height int) *freezer {
	return &freezer{
		width:  width,
		depth:  depth,
		height: height,
	}
}

func (f freezer) GetInfo() {
	fmt.Printf("Information about your freezer: \n----------\nWidth: %d\nDepth: %d\nHeight: %d\n", f.width, f.depth, f.height)
}
