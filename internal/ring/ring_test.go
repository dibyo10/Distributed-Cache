package ring


import (
	"fmt"
	"testing"
)

func TestDistribution(t *testing.T) {
	r := NewRing(500)          
	nodes := []string{"node-a", "node-b", "node-c", "node-d"}
	for _, n := range nodes {
		r.AddNode(n)
	}

	counts := make(map[string]int)
	const numKeys = 100000
	for i := 0; i < numKeys; i++ {
		key := fmt.Sprintf("key-%d", i)
		owner := r.GetNode(key)
		counts[owner]++
	}

	expected := numKeys / len(nodes)     
	tolerance := 0.15                    
	for _, n := range nodes {
		got := counts[n]
		diff := float64(got-expected) / float64(expected)
		if diff < -tolerance || diff > tolerance {
			t.Errorf("node %s got %d keys (%.1f%% off even); expected ~%d",
				n, got, diff*100, expected)
		}
		t.Logf("node %s: %d keys (%.1f%% off even)", n, got, diff*100)
	}
}

func TestRemapping(t *testing.T) {
	r := NewRing(500)
	nodes := []string{"node-a", "node-b", "node-c", "node-d"}
	for _, n := range nodes {
		r.AddNode(n)
	}

	const numKeys = 100000
	before := make(map[string]string) // key → owner
	for i := 0; i < numKeys; i++ {
		key := fmt.Sprintf("key-%d", i)
		before[key] = r.GetNode(key)
	}

	// remove one node
	r.RemoveNode("node-c")

	moved := 0
	for i := 0; i < numKeys; i++ {
		key := fmt.Sprintf("key-%d", i)
		if r.GetNode(key) != before[key] {
			moved++
		}
	}

	movedPct := float64(moved) / float64(numKeys) * 100
	t.Logf("removed 1 of 4 nodes: %.1f%% of keys remapped", movedPct)

	// consistent hashing: only the removed node's share (~25%) should move.
	// modulo would move ~75%. Assert well under half.
	if movedPct > 35 {
		t.Errorf("too many keys remapped: %.1f%% (expected ~25%%, modulo would be ~75%%)", movedPct)
	}
}