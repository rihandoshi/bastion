package main

import (
	"context"
	"fmt"
	"time"

	bastionrpc "bastion/internal/rpc"
	pb "bastion/proto"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status <job-id>",
	Short: "Get the status of a submitted job",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		jobID := args[0]

		conn, err := bastionrpc.NewClient(coordinatorAddress)
		if err != nil {
			return fmt.Errorf("failed to connect to coordinator: %w", err)
		}
		defer conn.Close()

		ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
		defer cancel()

		client := pb.NewCoordinatorClient(conn)
		response, err := client.GetJob(ctx, &pb.GetJobRequest{JobId: jobID})
		if err != nil {
			return fmt.Errorf("failed to get job: %w", err)
		}

		assignedAgent := response.AssignedAgentId
		if assignedAgent == "" {
			assignedAgent = "None"
		}

		createdAt := time.Unix(response.CreatedAt, 0)
		fmt.Printf(
			"Job ID:          %s\n"+
				"User:            %s\n"+
				"Image:           %s\n"+
				"Command:         %v\n"+
				"CPU:             %d\n"+
				"RAM:             %d GB\n"+
				"GPU:             %d\n"+
				"Status:          %s\n"+
				"Assigned Agent:  %s\n"+
				"Epoch:           %d\n"+
				"Created At:      %s\n",
			response.JobId,
			response.UserName,
			response.Image,
			response.Command,
			response.Cpu,
			response.Ram,
			response.Gpu,
			response.Status,
			assignedAgent,
			response.Epoch,
			createdAt.Format("2006-01-02 15:04:05"),
		)
		return nil
	},
}

