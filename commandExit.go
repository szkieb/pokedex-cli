package main

import (
	"errors"
	"os"
	"time"
)

func commandExit() error {
	go func() {
		time.Sleep(2 * time.Second)
		os.Exit(0)
	}()

	return errors.New("Closing the Pokedex... Goodbye!")
}
