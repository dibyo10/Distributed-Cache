package cache

import (
	"testing"
	"fmt"
)


func BenchmarkSafeCacheParallel(b *testing.B) {
    c := NewSafeCache[string](10000)
    keys := make([]string, 10000)
    for i := range keys {
       keys[i] = fmt.Sprintf("key%d", i)
       c.Put(keys[i], "v")
    }
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
     i := 0
     for pb.Next() {
        k := keys[i%len(keys)]
        if i%10 == 0 {
            c.Put(k, "v")   
        } else {
            c.Get(k)         
        }
        i++
      }
    })
}

func BenchmarkShardedCacheParallel(b *testing.B) {
    c := NewShardedCache[string](16,10000)
    keys := make([]string, 10000)
    for i := range keys {
       keys[i] = fmt.Sprintf("key%d", i)
       c.Put(keys[i], "v")
    }
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
     i := 0
     for pb.Next() {
        k := keys[i%len(keys)]
        if i%10 == 0 {
            c.Put(k, "v")   
        } else {
            c.Get(k)         
        }
        i++
      }
    })
}