package cache

import (
	"time"
)

func (c *Cache) reapLoop(interval time.Duration) {

	for {

		for i := range c.cacheMap {
			if time.Since(c.cacheMap[i].createdAt) > interval {
				c.mutex.Lock()
				delete(c.cacheMap, i)
				c.mutex.Unlock()
			}
		}
	}
}
