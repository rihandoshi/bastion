package main

import (
	"bastion/internal/agent"
)

func main() {
	agent := &agent.Agent{
		AgentId: "agent-1",
		Cpu:     8,
		Gpu:     2,
		Ram:     16,
	}
	err := agent.RegisterWithCoordinator("localhost:50051")
	if err != nil {
		panic(err)
	}
}
