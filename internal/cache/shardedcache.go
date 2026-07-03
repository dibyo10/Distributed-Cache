package cache

import(
	"sync"
	"distributed-cache/internal/lru"
	"distributed-cache/helpers"
	
)

type shard[V any] struct{
	mu sync.Mutex
	cache *lru.Cache[V]
}

type ShardedCache[V any] struct{

	shards []*shard[V]
	numShards int

}

func (c *ShardedCache[V]) getShard(key string) *shard[V] {
	idx := helpers.Fnv32(key) % uint32(c.numShards)
	return c.shards[idx]
}

func NewShardedCache[V any](numShards, totalCapacity int) *ShardedCache[V] {
	shards := make([]*shard[V], numShards)
	perShard := totalCapacity / numShards
	for i := range shards {
		shards[i] = &shard[V]{
			cache: lru.NewCache[V](perShard),
		}
	}
	return &ShardedCache[V]{
		shards:    shards,
		numShards: numShards,
	}
}

func (c *ShardedCache[V]) Get(key string) (V, bool) {
	s := c.getShard(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cache.Get(key)
}

func (c *ShardedCache[V]) Put(key string, value V) {
	s := c.getShard(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache.Put(key, value)
}
