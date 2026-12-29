package main

import (
	"context"
	"fmt"
	"time"

	bastionrpc "bastion/internal/rpc"
	pb "bastion/proto"

	"github.com/spf13/cobra"
)

var (
	username string
	image    string
	cpu      int32
	ram      int32
	gpu      int32
)

var submitCmd = &cobra.Command{
	Use:   "submit",
	Short: "Submit a distributed compute job",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		conn, err := bastionrpc.NewClient(coordinatorAddress)
		if err != nil {
			return fmt.Errorf("failed to connect to coordinator: %w", err)
		}
		defer conn.Close()

		ctx, cancel := context.WithTimeout(
			cmd.Context(),
			5*time.Second,
		)
		defer cancel()

		client := pb.NewCoordinatorClient(conn)
		response, err := client.SubmitJob(ctx, &pb.SubmitJobRequest{
			UserName: username,
			Image:    image,
			Command:  args,
			Cpu:      cpu,
			Ram:      ram,
			Gpu:      gpu,
		})
		if err != nil {
			return fmt.Errorf("failed to submit job: %w", err)
		}

		fmt.Printf("job submitted: %s\n", response.JobId)
		return nil
	},
}

func init() {
	submitCmd.Flags().StringVar(&username, "user", "", "Name of the user")
	submitCmd.Flags().StringVar(&image, "image", "", "Container image")
	submitCmd.Flags().Int32Var(&cpu, "cpu", 1, "Number of CPU cores")
	submitCmd.Flags().Int32Var(&ram, "ram", 1, "RAM in GB")
	submitCmd.Flags().Int32Var(&gpu, "gpu", 0, "Number of GPUs")

	submitCmd.MarkFlagRequired("user")
	submitCmd.MarkFlagRequired("image")
}
