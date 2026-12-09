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
