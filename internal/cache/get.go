package cache

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if entry, ok := c.cacheMap[key]; ok == true {
		return entry.val, true
	}

	return []byte{}, false
}
