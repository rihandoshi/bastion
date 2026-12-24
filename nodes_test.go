package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentAddNode(t *testing.T) {
	var manager NodeManager
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			manager.addNode(Node{
				ID:     fmt.Sprintf("node%d", id),
				CPU:    4,
				RAM:    16,
				GPU:    1,
				Status: "active",
			})
		}(i)
	}

	wg.Wait()

	nodes := manager.listNodes()

	if len(nodes) != 100 {
		t.Errorf("expected 100 nodes, got %d", len(nodes))
	}
}
