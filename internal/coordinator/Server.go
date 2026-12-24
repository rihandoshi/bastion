package coordinator

import (
	"context"
	"fmt"
	"net"

	pb "bastion/proto"

	"google.golang.org/grpc"
)

type Server struct {
	pb.UnimplementedCoordinatorServer
	grpcServer *grpc.Server
}

func NewServer() *Server {
	return &Server{
		grpcServer: grpc.NewServer(),
	}
}

func (s *Server) Start(port string) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	pb.RegisterCoordinatorServer(s.grpcServer, s)
	fmt.Println("Coordinator listening on port", port)

	return s.grpcServer.Serve(lis)
}

func (s *Server) RegisterAgent(ctx context.Context, req *pb.RegisterAgentRequest) (*pb.RegisterAgentResponse, error) {
	fmt.Println("Agent registered:", req.AgentId)

	return &pb.RegisterAgentResponse{
		Success: true,
		Message: "Agent registered successfully",
	}, nil
}
