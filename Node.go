package main

import (
	"encoding/json"
	"net/http"
)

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

func (nm *NodeManager) AddNode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()
	var node Node
	err := json.NewDecoder(r.Body).Decode(&node)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	nm.nodes = append(nm.nodes, node)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(node)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

}
