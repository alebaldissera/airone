package controller

import (
	cliconfig "github.com/alebaldissera/airone/cli/cli-config"
	"github.com/spf13/cobra"
)

var controllerName *string

var controllerCommand = &cobra.Command{
	Use:     "controller",
	Aliases: []string{"c"},
	Short:   "Interact with registered controllers",

	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return cliconfig.ReadConfig()
	},
}

var runnerCommand = &cobra.Command{
	Use:     "runner",
	Aliases: []string{"r"},
	Short:   "Manage controllers runner",
}

func GetControllerCommand() *cobra.Command {
	controllerName = controllerCommand.PersistentFlags().StringP("name", "n", "", "Specify the name of the controller")
	controllerCommand.AddCommand(runnerCommand)

	runnerCommand.AddCommand(getListRunnerCommand())

	return controllerCommand
}
