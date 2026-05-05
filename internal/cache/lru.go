// Package cache implements a Least Recently Used (LRU) cache data structure.
package cache

type Node struct {
	key, value int
	prev, next *Node
}

type LRUCache struct {
	capacity int
	cache    map[int]*Node

	head *Node
	tail *Node
}

func NewLRUCache(capacity int) *LRUCache {
	head := &Node{}
	tail := &Node{}

	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     head,
		tail:     tail,
	}
}

func (lru *LRUCache) remove(node *Node) {
	prev := node.prev
	next := node.next

	prev.next = next
	next.prev = prev
}

func (lru *LRUCache) addFront(node *Node) {
	node.next = lru.head.next
	node.prev = lru.head

	lru.head.next.prev = node
	lru.head.next = node
}

func (lru *LRUCache) moveToFront(node *Node) {
	lru.remove(node)
	lru.addFront(node)
}

func (lru *LRUCache) Get(key int) int {
	if node, ok := lru.cache[key]; ok {
		lru.moveToFront(node)
		return node.value
	}

	return -1
}

func (lru *LRUCache) Put(key, value int) {
	if node, ok := lru.cache[key]; ok {
		node.value = value
		lru.moveToFront(node)
		return
	}

	if len(lru.cache) >= lru.capacity {
		lruNode := lru.tail.prev

		lru.remove(lruNode)
		delete(lru.cache, lruNode.key)
	}

	newNode := &Node{
		key:   key,
		value: value,
	}

	lru.addFront(newNode)
	lru.cache[key] = newNode
}
