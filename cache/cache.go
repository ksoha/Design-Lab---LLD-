package main

//cache : 1. store data using a key
//        2. retrieve data using that key

type Cache struct {
	data map[string]string //map to store key-value pairs
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]string), //initialize the map
	}
}

func (c *Cache) Set(key string, value string) {
	c.data[key] = value //store the value in the map using the key
}

func (c *Cache) Get(key string) (string, bool) {
	value, exists := c.data[key]
	return value, exists
}

func (c *Cache) Delete(key string) {
	delete(c.data, key) //remove the key-value pair from the map
}
