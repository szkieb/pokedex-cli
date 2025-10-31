package main

import (
	"szkieb/pokedex/internal/api"
	"time"
)

func main() {
	client := api.NewClient(5 * time.Second)
	cfg := &config{client: client}
	startRepl(cfg)
}
