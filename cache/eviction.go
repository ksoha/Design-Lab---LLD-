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

func NewLRU(capacity int) *LRU {
	return &LRU{
		capacity: capacity,
		item:     make(map[string]*Node),
	}
}

//function to add a node to the front because
//Head : most recently used (MRU)
//Tail : least recently used (LRU)

func (l *LRU) addToFront(node *Node) {

	node.prev = nil
	node.next = l.head
	if l.head != nil { //
		l.head.prev = node
	} else {
		l.tail = node
	}

	l.head = node

}

func (l *LRU) removeNode(node *Node) {
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		l.head = node.next
	}

	if node.next != nil {
		node.next.prev = node.prev
	} else {
		l.tail = node.prev
	}

	node.prev = nil
	node.next = nil
}

func (l *LRU) moveToFront(node *Node) {
	if l.head == node {
		return
	}

	l.removeNode(node)
	l.addToFront(node)
}
