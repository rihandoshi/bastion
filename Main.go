package main

import (
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!\n")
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
