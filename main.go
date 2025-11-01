package main

import (
	"szkieb/pokedex/internal/api"
	"time"
)

func main() {
	client := api.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{client: client}
	startRepl(cfg)
}
