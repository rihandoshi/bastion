package main

type Node struct {
	ID     string `json:"id"`
	CPU    int    `json:"cpu"`
	RAM    int    `json:"ram"`
	GPU    int    `json:"gpu"`
	Status string `json:"status"`
}

type NodeManager struct {
	nodes []Node
}

func (nm *NodeManager) addNode(node Node) {
	nm.nodes = append(nm.nodes, node)
}
