package api

import (
	"net/http"
	"szkieb/pokedex/internal/cache"
	"time"
)

type Client struct {
	httpClient http.Client
	cache      *cache.Cache
}

func NewClient(timeout time.Duration, cache *cache.Cache) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: cache,
	}
}
