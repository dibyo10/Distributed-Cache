package lru


type node[V any] struct{
	key string
	value V
	prev *node[V]
	next *node[V]
}

type Cache[V any] struct{
	capacity int
	items map[string]*node[V]
	head *node[V]
	tail *node[V]
}

func NewCache[V any] (capacity int) *Cache[V]{
	head:= &node[V]{}
	tail:= &node[V]{}

	head.next = tail
	tail.prev = head

	return &Cache[V]{
		capacity: capacity,
		items: make(map[string]*node[V]),
		head: head,
		tail: tail,
	}
}