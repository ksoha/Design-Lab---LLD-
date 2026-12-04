package main

// router.go decides which shrad should receive which data
// router struct will contain a collection of shrads
type Router struct {
	Shards []*Shard //slice of pointers to Shard
	//each eliment is a pointer to a shard struct
}

func NewRouter(numberofShards int) *Router {
	//router will maintain multiple shrad objects
	shards := make([]*Shard, numberofShards)

	for i := 0; i < numberofShards; i++ {
		shards[i] = NewShard(i) //create a new shard and assign it to the slice
	}

	return &Router{
		Shards: shards, //assign the slice of shards to the router struct
	}
}

func (r *Router) GetShard(userID int) *Shard {

	//using the modulo operator to determine which shard to use based on the userID
	shardIdx := userID % len(r.Shards)

	return r.Shards[shardIdx] //return the shard at the calculated index
}

func (r *Router) Insert(user User) {
	shard := r.GetShard(user.ID) //get the appropriate shard for the user based on the ID
	shard.Insert(user)           //insert the user into the appropriate shard
}

func (r *Router) GetUser(userID int) (User, bool) {
	shard := r.GetShard(userID)  //get the appropriate shard for the user based on the ID
	return shard.GetUser(userID) //retrive the user from the appropriate shard
}
