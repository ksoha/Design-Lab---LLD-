package main

import "fmt"

func main() {
	router := NewRouter(3) //create a new router with 3 shards

	//insert some sample users into the router
	users := []User{
		{ID: 101, Name: "Alex"},
		{ID: 102, Name: "Sam"},
		{ID: 103, Name: "John"},
		{ID: 104, Name: "Chris"},
		{ID: 105, Name: "Mike"},
		{ID: 106, Name: "David"},
	}

	for _, user := range users {
		//get the shard for the user based on the ID
		shard := router.GetShard(user.ID)
		//insert the user into the appropriate shard
		router.Insert(user)

		fmt.Println("Inserted user:", user.Name, "into shard:", shard.ID)
	}

	fmt.Println("\nFetching user:")

	user, exists := router.GetUser(104)

	if exists {
		fmt.Printf("Found user: %+v\n", user)
	} else {
		fmt.Println("User not found")
	}
}
