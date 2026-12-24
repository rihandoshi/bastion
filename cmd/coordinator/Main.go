package main

import (
	"log"
	"bastion/internal/coordinator"
)

func main() {
	server := coordinator.NewServer()

	if err := server.Start("50051"); err != nil {
		log.Fatal(err)
	}
}
