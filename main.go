package main

import (
	"fmt"
	"os"

	"go-commodore-pet/pet"
)

func main() {
	romDir := os.Getenv("PET_ROM_DIR")
	if romDir == "" {
		home, _ := os.UserHomeDir()
		romDir = home + "/Documents/commodore_pet"
	}

	machine, err := pet.New(romDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Commodore PET 4032 Emulator")
	fmt.Println("Press Ctrl-C to exit")
	fmt.Println("Starting...")

	if err := machine.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
