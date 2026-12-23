package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!\n")
}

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
	err := json.NewEncoder(w).Encode(nm.nodes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	http.HandleFunc("/", hello)
	var manager NodeManager = NodeManager{}

	http.HandleFunc("/health", getHealth)
	http.HandleFunc("/nodes", manager.getNodes)
	http.HandleFunc("/nodes/add", manager.AddNode)

	fmt.Println("Server started on port 8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
