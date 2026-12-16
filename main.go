package main

import (
	"fmt"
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
		_, err = f.AddOccupant(occupant)
		if err != nil {
			fmt.Printf("%v\n", err)
		}
	}

	fmt.Printf("%s", f)
}
