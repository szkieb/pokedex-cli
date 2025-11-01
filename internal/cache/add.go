package cache

import "time"

func (c *Cache) Add(key string, val []byte) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.cacheMap[key] = cacheEntry{
		createdAt: time.Now().UTC(),
		val:       val,
	}
}
