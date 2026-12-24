package main

import (
	"sync"
)

type Node struct {
	ID     string `json:"id"`
	CPU    int    `json:"cpu"`
	RAM    int    `json:"ram"`
	GPU    int    `json:"gpu"`
	Status string `json:"status"`
}

type NodeManager struct {
	rwmu  sync.RWMutex
	nodes []Node
}

func (nm *NodeManager) addNode(node Node) {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()
	nm.nodes = append(nm.nodes, node)
}

func (nm *NodeManager) listNodes() []Node {
	nm.rwmu.RLock()
	defer nm.rwmu.RUnlock()
	result := make([]Node, len(nm.nodes))
	copy(result, nm.nodes)
	return result
}
