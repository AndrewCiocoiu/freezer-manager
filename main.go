package main

import (
	"log"

	"github.com/AndrewCiocoiu/freezer-manager/freezer"
)

const (
	defaultWidth  = 37
	defaultDepth  = 39
	defaultHeight = 24
)

func main() {
	f, err := freezer.New(defaultWidth, defaultDepth, defaultHeight)
	if err != nil {
		log.Fatalf("%v", err)
	}

	occupants := []string{"Andrei", "Razvan", "Mihai", "Bogdan"}

	for _, occupant := range occupants {
		err = f.AddOccupant(occupant)
		if err != nil {
			log.Fatalf("%v", err)
		}
	}

	f.GetInfo()
}
