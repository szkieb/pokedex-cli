package cache

import (
	"sync"
	"time"
)

type Cache struct {
	cacheMap map[string]cacheEntry
	mutex    *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}
