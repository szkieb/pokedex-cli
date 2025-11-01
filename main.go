package main

import (
	"szkieb/pokedex/internal/api"
	"szkieb/pokedex/internal/cache"
	"time"
)

func main() {
	cache := cache.NewCache(5 * time.Second)
	client := api.NewClient(5*time.Second, &cache)
	cfg := &config{client: client}
	startRepl(cfg)
}
