package pokecache

type Cache struct {
	keyVal				map[string][]byte
}

func NewCache() *Cache {
	return &Cache{
		keyVal: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.keyVal[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	item, ok := c.keyVal[key]
	if ok {
		return item, true
	}
	return nil, false
}
