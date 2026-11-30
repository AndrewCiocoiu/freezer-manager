package freezer

import "time"

type Item struct {
	name       string
	width      int
	depth      int
	height     int
	freezer    *Freezer
	owner      *occupant
	expiryDate time.Time
}

func (i *Item) Name() string {
	return i.name
}

func (i *Item) Volume() int {
	return i.depth * i.height * i.width
}

func (i *Item) PercentageOfOccupiedVolume() float64 {
	return (float64(i.Volume()) / float64(i.freezer.Volume())) * 100
}

// If not allowed should also return a reason why occupant is not allowed to add item to freezer
func isOccupantAllowedToAddItem(i *Item, o *occupant, f *Freezer) (bool, string) {
	if i.Volume() <= f.FreeVolume() {
		return true, ""
	} else {
		return false, "Not enough freezer capacity left."
	}
}

func calculateExpiryDateOfItem(i *Item, o *occupant, f *Freezer) time.Time {
	return time.Now().Add(time.Hour * 24 * 14)
}
