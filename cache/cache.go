package main

import "time"

//cache : 1. store data using a key
//        2. retrieve data using that key

type Cache struct {
	data map[string]Item //map to store key-value pairs
}

// Item struct stores value ans its expiration time : for TTL
type Item struct {
	Value      string
	Expiration time.Time
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]Item), //initialize the map
	}
}

func (c *Cache) Set(key string, value string, ttl time.Duration) {
	c.data[key] = Item{
		Value:      value,
		Expiration: time.Now().Add(ttl), //set expiration time to 5 minutes from now
	}
}

func (c *Cache) Get(key string) (string, bool) {
	value, exists := c.data[key]
	if !exists {
		return "", false
	}
	if time.Now().After(value.Expiration) {
		delete(c.data, key) //remove the expired key-value pair from the map
		return "", false
	}
	return value.Value, true
}

func (c *Cache) Delete(key string) {
	delete(c.data, key) //remove the key-value pair from the map
}
