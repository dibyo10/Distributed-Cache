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

func (c *Cache[V]) addFront(n *node[V]){

	n.prev = c.head
	n.next = c.head.next
	c.head.next.prev = n
	c.head.next = n
	
}

func (c *Cache[V]) remove(n *node[V]){
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *Cache[V]) Get(key string) (V,bool){

	node, ok:= c.items[key]

	if !ok{
		var zero V
		return zero,false
	}
	c.remove(node)
	c.addFront(node)

	return node.value , true

}