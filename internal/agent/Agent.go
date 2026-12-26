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

// TODO: Move RegisterWithCoordinator into Start method that does gRPC, handling connection creation errors
//  and then creating the protobuf client. then call registration followed by sendheartbeat

func (a *Agent) Start(coordinatorAddress string) error {
	// Create a gRPC connection to the coordinator
	fmt.Printf("Registering agent %s with coordinator at %s\n", a.AgentId, coordinatorAddress)
	conn, err := grpc.NewClient(coordinatorAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		return fmt.Errorf("failed to connect to coordinator: %v", err)
	}

	defer conn.Close()

	client := pb.NewCoordinatorClient(conn)

	err2 := a.RegisterWithCoordinator(client)
	if err2 != nil {
		return fmt.Errorf("failed to register agent with coordinator: %v", err2)
	}

	heartbeaterror := a.SendHeartBeat(client)
	if heartbeaterror != nil {
		return fmt.Errorf("failed to send heartbeat: %v", heartbeaterror)
	}

	return nil

}

// Now a method that registers the agent with the coordinator
func (a *Agent) RegisterWithCoordinator(client pb.CoordinatorClient) error {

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

func (a *Agent) SendHeartBeat(client pb.CoordinatorClient) error {
	stream, err := client.HeartBeat(context.Background())
	if err != nil {
		return fmt.Errorf("failed to start heartbeat stream: %w", err)
	}

	ticker := time.NewTicker(2 * time.Second)

	defer ticker.Stop()

	for range ticker.C {
		err := stream.Send(&pb.HeartBeatRequest{
			AgentId: a.AgentId,
		})
		if err != nil {
			return fmt.Errorf("failed to send heartbeat: %w", err)
		}
		fmt.Printf("Sent heartbeat for agent %s\n", a.AgentId)

		res, err2 := stream.Recv()
		if err2 != nil {
			return fmt.Errorf("failed to receive heartbeat response: %w", err2)
		}
		fmt.Printf("Received heartbeat response for agent %s: %v\n", a.AgentId, res)

		if !res.Ack {
			return fmt.Errorf("heartbeat not acknowledged by coordinator for agent %s", a.AgentId)
		}

	}
	return nil

}
