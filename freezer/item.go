package freezer

import "time"

type item struct {
	name                       string
	width                      int
	depth                      int
	height                     int
	volume                     int
	percentageOfOccupiedVolume float64
	owner                      *occupant
	expiryDate                 time.Time
}

// If not allowed should also return a reason why occupant is not allowed to add item to freezer
func isOccupantAllowedToAddItem(i *item, o *occupant, f *freezer) (bool, string) {
	if i.volume <= f.freeVolume {
		return true, ""
	} else {
		return false, "Not enough freezer capacity left."
	}
}

func calculateExpiryDateOfItem(i *item, o *occupant, f *freezer) time.Time {
	return time.Now().Add(time.Hour * 24 * 14)
}
