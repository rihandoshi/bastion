package main

import (
	"os"

	"github.com/spf13/cobra"
)

var coordinatorAddress string

var rootCmd = &cobra.Command{
	Use:   "coop",
	Short: "Bastion distributed compute CLI",
}

func main() {
	rootCmd.AddCommand(submitCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.PersistentFlags().StringVar(
		&coordinatorAddress,
		"coordinator",
		"localhost:50051",
		"Coordinator gRPC address",
	)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
