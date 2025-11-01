package cache

import (
	"time"
)

func (c *Cache) reapLoop(interval time.Duration) {
	timer := time.NewTicker(interval)

	for t := range timer.C {

		c.reap(t, interval)
	}
}

func (c *Cache) reap(t time.Time, interval time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	for i := range c.cacheMap {
		if c.cacheMap[i].createdAt.Before(t.Add(-interval)) {
			delete(c.cacheMap, i)
		}
	}
}
