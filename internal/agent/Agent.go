package agent

import (
	"context"
	"fmt"
	"time"

	pb "bastion/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Agent struct {
	AgentId string
	Cpu     int32
	Gpu     int32
	Ram     int32
}

// Now a method that registers the agent with the coordinator
func (a *Agent) RegisterWithCoordinator(coordinatorAddress string) error {

	fmt.Printf("Registering agent %s with coordinator at %s\n", a.AgentId, coordinatorAddress)
	conn, err := grpc.NewClient(coordinatorAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		return fmt.Errorf("failed to connect to coordinator: %v", err)
	}

	defer conn.Close()

	client := pb.NewCoordinatorClient(conn)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	response, err := client.RegisterAgent(ctx, &pb.RegisterAgentRequest{
		AgentId: a.AgentId,
		Cpu:     a.Cpu,
		Gpu:     a.Gpu,
		Ram:     a.Ram,
	})
	if err != nil {
		return fmt.Errorf("failed to register agent: %w", err)
	}
	if !response.Success {
		return fmt.Errorf("failed to register agent: %s", response.Message)
	}
	fmt.Printf("Agent registered successfully: %v\n", response)
	return nil

}
