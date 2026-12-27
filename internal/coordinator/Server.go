package coordinator

import (
	"context"
	"fmt"
	"io"
	"net"
	"time"

	pb "bastion/proto"

	"google.golang.org/grpc"
)

type Server struct {
	pb.UnimplementedCoordinatorServer
	grpcServer    *grpc.Server
	agentRegistry *AgentRegistry
}

func NewServer() *Server {
	return &Server{
		grpcServer:    grpc.NewServer(),
		agentRegistry: NewAgentRegistry(),
	}
}

func (s *Server) Start(port string) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}
	go s.MonitorAgents()
	pb.RegisterCoordinatorServer(s.grpcServer, s)
	fmt.Println("Coordinator listening on port", port)

	return s.grpcServer.Serve(lis)
}

func (s *Server) RegisterAgent(ctx context.Context, req *pb.RegisterAgentRequest) (*pb.RegisterAgentResponse, error) {
	fmt.Println("Agent registered:", req.AgentId)

	agentInfo := AgentInfo{
		AgentId:       req.AgentId,
		Cpu:           req.Cpu,
		Gpu:           req.Gpu,
		Ram:           req.Ram,
		Status:        Active,
		LastHeartbeat: time.Now(),
	}

	s.agentRegistry.AddAgent(agentInfo)
	fmt.Println("Registered agents:", s.agentRegistry.ListAgents())
	return &pb.RegisterAgentResponse{
		Success: true,
		Message: "Agent registered successfully",
	}, nil
}

func (s *Server) HeartBeat(stream pb.Coordinator_HeartBeatServer) error {

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		found := s.agentRegistry.UpdateHeartbeat(req.AgentId)

		err2 := stream.Send(&pb.HeartBeatResponse{
			Ack: found,
		})

		if err2 != nil {
			return err2
		}

	}
}

func (s *Server) MonitorAgents() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		s.agentRegistry.DetectInactiveAgents(10 * time.Second)

	}
}