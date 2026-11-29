package freezer

import "time"

type item struct {
	width                      int
	depth                      int
	height                     int
	volume                     int
	percentageOfOccupiedVolume float32
	owner                      *occupant
	expiryDate                 time.Time
}
