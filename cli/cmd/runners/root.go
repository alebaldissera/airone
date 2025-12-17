package runners

import (
	cliconfig "github.com/alebaldissera/airone/cli/cli-config"
	"github.com/spf13/cobra"
)

var (
	runnerCommand = &cobra.Command{
		Use:   "runners",
		Short: "Manage runner instances",

		// Ensure config loaded correctly
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return cliconfig.ReadConfig()
		},
	}
)

func GetRunnerCommand() *cobra.Command {
	runnerCommand.AddCommand(heathCheckCommand)
	runnerCommand.AddCommand(summaryCommand)
	runnerCommand.AddCommand(getInvokeCommand())

	return runnerCommand
}
