package cache

import(
	"sync"
	"distributed-cache/internal/lru"
)

type SafeCache[V any] struct{

	cache *lru.Cache[V]
	mu sync.Mutex

}

func NewSafeCache[V any] (capacity int) *SafeCache[V]{
	return &SafeCache[V]{
		cache: lru.NewCache[V](capacity),
	}
}
func (s *SafeCache[V]) Get(key string) (V, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cache.Get(key)
}

func (s *SafeCache[V]) Put(key string, value V) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache.Put(key, value)
}