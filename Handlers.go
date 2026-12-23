package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func getHealth(w http.ResponseWriter, r *http.Request) {
	// Returns if the server is running or not
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintf(w, "Server is running\n")
}

func (nm *NodeManager) getNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(nm.nodes); err != nil {
		fmt.Println("JSON encoding error:", err)
	}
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

	nm.addNode(node)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(node)
	if err := json.NewEncoder(w).Encode(node); err != nil {
		fmt.Println("JSON encoding error:", err)
	}

}
