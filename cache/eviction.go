package main

//using LRU(least recently used) algorithm as eviction strategy for cache
//hashmap : to find cache entry in O(1) time.
//double linked list : to track which entry was used most recetly.

type Node struct {
	key  string //key associated with the cache entry
	item Item   //item which has value and expiration time
	prev *Node  //pointer to the previous node in the linked list
	next *Node  //pointer to the next node in the linked list
}

type LRU struct {
	capacity int              //maximum number of entries the cache can hold
	item     map[string]*Node //map that stores the key to its corresponding node for fast lookup
	head     *Node            //points to the most recently used node MRU
	tail     *Node            //points to the least recently used node LRU
}
