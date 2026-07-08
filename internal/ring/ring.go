package ring

import (
	"slices"
	"sort"
	"strconv"

	"github.com/cespare/xxhash/v2"
)

type Ring struct {
	positions []uint32
	nodeMap   map[uint32]string
	virtuals  int
}

func NewRing(virtuals int) *Ring {
	return &Ring{
		nodeMap:  make(map[uint32]string),
		virtuals: virtuals,
	}
}

func (r *Ring) AddNode(node string) {
	for i := 0; i < r.virtuals; i++ {
		h := hashKey(node + "#" + strconv.Itoa(i))
		r.positions = append(r.positions, h)
		r.nodeMap[h] = node
	}
	slices.Sort(r.positions)
}

func hashKey(s string) uint32 {
	return uint32(xxhash.Sum64String(s))
}

func (r *Ring) GetNode(key string) string {
	if len(r.positions) == 0 {

		return ""

	}

	h := hashKey(key)
	idx := sort.Search(len(r.positions), func(i int) bool {
		return r.positions[i] >= h
	})

	if idx == len(r.positions) {

		idx = 0

	}

	return r.nodeMap[r.positions[idx]]

}

func (r *Ring) RemoveNode (node string){
	toRemove := make(map[uint32]bool)
	for i:=0 ; i < r.virtuals ; i++{
		h:=hashKey(node + "#" + strconv.Itoa(i))
		toRemove[h]=true
		delete(r.nodeMap,h)
	}
	filtered := r.positions[:0]   
    for _, p := range r.positions {
       if !toRemove[p] {
           filtered = append(filtered, p)
       }
   }
   r.positions = filtered
}
