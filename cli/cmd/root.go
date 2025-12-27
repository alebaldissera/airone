package cmd

import (
	"log"
	"os"

	"github.com/alebaldissera/airone/cli/cmd/config"
	"github.com/alebaldissera/airone/cli/cmd/controller"
	"github.com/alebaldissera/airone/cli/cmd/runners"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "airone",
	Short: "Airone is a lightweight FaaS platform",
	// Run: func(cmd *cobra.Command, args []string) {
	// 	return
	// },
	Version: "1.0.0",
}

func Execute() {
	rootCmd.AddCommand(runners.GetRunnerCommand())
	rootCmd.AddCommand(config.GetConfigCommand())
	rootCmd.AddCommand(controller.GetControllerCommand())

	if err := rootCmd.Execute(); err != nil {
		log.Fatalln(err)
		os.Exit(1)
	}
}
