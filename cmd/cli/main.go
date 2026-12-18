package main

import (
	"fmt"
	"log"

	"github.com/AndrewCiocoiu/freezer-manager/internal/service"
	"github.com/AndrewCiocoiu/freezer-manager/internal/storage/memory"
	"github.com/AndrewCiocoiu/freezer-manager/internal/storage/wal"
)

const (
	defaultWidth  = 37
	defaultDepth  = 39
	defaultHeight = 24
)

func main() {
	repo := memory.NewRepo()
	walLog, err := wal.NewWAL("freezer.wal")
	if err != nil {
		log.Fatalf("%v", err)
	}

	defer walLog.Close()

	srv := service.NewFreezerService(repo, walLog)

	freezerID, err := srv.CreateFreezer(defaultWidth, defaultDepth, defaultHeight)
	if err != nil {
		log.Fatalf("%v", err)
	}

	occupants := []string{"Andrei", "Razvan", "Mihai", "Bogdan"}

	for _, occupantName := range occupants {
		_, err = srv.AddOccupant(freezerID, occupantName)
		if err != nil {
			fmt.Printf("%v\n", err)
		}
	}

	freezerString, err := srv.FreezerString(freezerID)
	if err != nil {
		fmt.Printf("FreezerString: %v\n", err)
	}

	fmt.Printf("%s", freezerString)
}
