package coordinator

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	pb "bastion/proto"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedCoordinatorServer
	grpcServer    *grpc.Server
	agentRegistry *AgentRegistry
	jobRegistry   *JobRegistry
}

func NewServer() *Server {
	return &Server{
		grpcServer:    grpc.NewServer(),
		agentRegistry: NewAgentRegistry(),
		jobRegistry:   NewJobRegistry(),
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

func (s *Server) SubmitJob(ctx context.Context, req *pb.SubmitJobRequest) (*pb.SubmitJobResponse, error) {
	if strings.TrimSpace(req.UserName) == "" {
		return nil, status.Error(codes.InvalidArgument, "Username must not be empty")
	}
	if req.Image == "" {
		return nil, status.Error(codes.InvalidArgument, "Image must not be empty")
	}
	if len(req.Command) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Command must not be empty")
	}

	if req.Cpu <= 0 {
		return nil, status.Error(codes.InvalidArgument, "CPU must be greater than 0")
	}
	if req.Gpu < 0 || req.Gpu > 1 {
		return nil, status.Error(codes.InvalidArgument, "GPU must be either 0 or 1")
	}
	if req.Ram <= 0 {
		return nil, status.Error(codes.InvalidArgument, "RAM must be greater than 0")
	}

	jobId := uuid.New().String()
	jobInfo := JobInfo{
		JobId:           jobId,
		UserName:        req.UserName,
		Image:           req.Image,
		Command:         req.Command,
		Cpu:             req.Cpu,
		Gpu:             req.Gpu,
		Ram:             req.Ram,
		Status:          PENDING,
		AssignedAgentId: "",
		Epoch:           0,
		CreatedAt:       time.Now(),
	}
	err := s.jobRegistry.AddJob(jobInfo)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"failed to submit job: %v", err,
		)
	}
	return &pb.SubmitJobResponse{
		JobId: jobId,
	}, nil
}

func (s *Server) GetJob(ctx context.Context, req *pb.GetJobRequest) (*pb.GetJobResponse, error) {
	foundJob, exists := s.jobRegistry.GetJob(req.JobId)

	if !exists {
		return nil, status.Error(codes.NotFound, "The job was not found")
	}

	return &pb.GetJobResponse{
		JobId:           foundJob.JobId,
		UserName:        foundJob.UserName,
		Image:           foundJob.Image,
		Command:         foundJob.Command,
		Cpu:             foundJob.Cpu,
		Gpu:             foundJob.Gpu,
		Ram:             foundJob.Ram,
		Status:          string(foundJob.Status),
		AssignedAgentId: foundJob.AssignedAgentId,
		Epoch:           foundJob.Epoch,
		CreatedAt:       foundJob.CreatedAt.Unix(),
	}, nil
}
