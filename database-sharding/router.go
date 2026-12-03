package main

// router.go decides which shrad should receive which data
// router struct will contain a collection of shrads
type Router struct {
	Shard []*Shard //slice of pointers to Shard
	//each eliment is a pointer to a shard struct
}
