package main

import "fmt"

func main() {

	cache := NewCache() //create a new cache instance

	cache.Set("user:101", "Alex")
	cache.Set("user:102", "Bob")

	value, exists := cache.Get("user:101") //retrieve value for key "user:101"
	if exists {
		fmt.Println("Cache hit:", value)
	} else {
		fmt.Println("Cache miss for key: user:101")
	}
}
