package freezer

import "fmt"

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

func New(width, depth, height int) *freezer {
	f := freezer{width: width, depth: depth, height: height}
	volume := width * depth * height

	f.volume = volume
	f.occupiedVolume = 0
	f.freeVolume = volume
	f.percentageOfFreeVolume = 100.0
	f.percentageOfOccupiedVolume = 0.0

	return &f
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

func (f *freezer) AddOccupant(name string) {
	o := occupant{name: name, nrOfItems: 0, totalOccupiedVolume: 0, percentageOfOccupiedVolume: 0.0}
	f.occupants = append(f.occupants, &o)

	fmt.Printf("Occupant %s added to the freezer.\n", name)
}
