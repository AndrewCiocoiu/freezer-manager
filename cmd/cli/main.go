package main

import (
	"fmt"
	"log"
	"time"

	"github.com/AndrewCiocoiu/freezer-manager/internal/freezer"
)

const (
	defaultWidth  = 37
	defaultDepth  = 39
	defaultHeight = 24
)

func checkPeriodicallyForItemsThatShouldBeRemoved(f *freezer.Freezer) {
	for {
		shouldBeRemoved := f.ShouldBeRemoved()

		//We should figure out what we want to do with these.
		for _, id := range shouldBeRemoved {
			fmt.Println(fmt.Sprintf("Item with ID %v should be removed", id))
		}

		time.Sleep(30 * time.Minute)
	}
}

func main() {
	f, err := freezer.NewFreezer(defaultWidth, defaultDepth, defaultHeight)
	if err != nil {
		log.Fatalf("%v", err)
	}

	go checkPeriodicallyForItemsThatShouldBeRemoved(f)

	occupants := []string{"Andrei", "Razvan", "Mihai", "Bogdan"}

	for _, occupant := range occupants {
		_, err = f.AddOccupant(occupant)
		if err != nil {
			fmt.Printf("%v\n", err)
		}
	}

	fmt.Printf("%s", f)
}
