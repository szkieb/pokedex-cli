package cache

import (
	"sync"
	"time"
)

func NewCache(interval time.Duration) *Cache {
	cache := Cache{cacheMap: make(map[string]cacheEntry), mutex: &sync.Mutex{}}
	go cache.reapLoop(interval)
	return &cache
}
