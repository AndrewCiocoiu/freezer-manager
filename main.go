package main

import "github.com/AndrewCiocoiu/freezer-manager/freezer"

const (
	defaultWidth  = 37
	defaultDepth  = 39
	defaultHeight = 24
)

func main() {
	f := freezer.New(defaultWidth, defaultDepth, defaultHeight)
	f.AddOccupant("Andrei")
	f.AddOccupant("Razvan")
	f.AddOccupant("Mihain")
	f.AddOccupant("Bogdan")

	f.GetInfo()
}
