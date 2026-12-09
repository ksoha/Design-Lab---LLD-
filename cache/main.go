package main

import (
	"fmt"
	"time"
)

func main() {

	cache := NewCache() //create a new cache instance

	cache.Set("user:101", "Alex", 5*time.Minute) //store value "Alex" for key "user:101" with
	cache.Set("user:102", "Bob", 5*time.Minute)  //store value "Bob" for key "user:102" with

	value, exists := cache.Get("user:101") //retrieve value for key "user:101"
	if exists {
		fmt.Println("Cache hit:", value)
	} else {
		fmt.Println("Cache miss for key: user:101")
	}
}
