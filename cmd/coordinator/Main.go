package main

import (
	"bastion/internal/coordinator"
	"log"
)

func main() {
	server := coordinator.NewServer()

	if err := server.Start("50051"); err != nil {
		log.Fatal(err)
	}
}
