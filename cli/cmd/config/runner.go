package config

import (
	"errors"
	"fmt"
	"strconv"

	cliconfig "github.com/alebaldissera/airone/cli/cli-config"
	runnerclient "github.com/alebaldissera/airone/cli/runner-client"
	"github.com/alebaldissera/airone/cli/types"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func parseHostAndPortFromArgs(args []string) string {
	port := "8080"
	if len(args) == 2 {
		port = args[1]
	}

	endpoint := fmt.Sprintf("http://%s:%s", args[0], port)
	return endpoint
}

func checkHostAndPortArgs(cmd *cobra.Command, args []string) error {
	if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
		return err
	}

	if len(args) == 2 {
		if _, err := strconv.Atoi(args[1]); err != nil {
			return errors.New("PORT argument must be an integer")
		}
	}

	return nil
}

var runner = &cobra.Command{
	Use:   "runner",
	Short: "Manage runners",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return cliconfig.ReadConfig()
	},
}

var addRunner = &cobra.Command{
	Use:     "add [HOST] [PORT]",
	Aliases: []string{"a"},
	Short:   "Add a new runner to config",
	Long: `Add a new runner to config. Args:
	- HOST: specify the host, can be an ip or domain,
	- PORT: specify the port (optional) [default=8080]

The command exit without errors if the specified runner already exists.`,

	ValidArgs: []string{"HOST", "PORT"},

	Args: checkHostAndPortArgs,

	Run: func(cmd *cobra.Command, args []string) {
		endpoint := parseHostAndPortFromArgs(args)
		err := runnerclient.CheckConnection(endpoint)

		if err != nil && !force {
			color.Red("Unable to connect to the remote runner")
			return
		}

		for _, r := range cliconfig.Config.Runners {
			if r.Endpoint == endpoint {
				color.Green("Runner already present")
				return
			}
		}

		cliconfig.Config.Runners = append(cliconfig.Config.Runners, types.RunnerConfig{
			Endpoint: endpoint,
		})

		cliconfig.SaveConfig()
		color.Green("Runner added successfully")
	},
}

var delRunner = &cobra.Command{
	Use:     "delete [HOST] [PORT]",
	Aliases: []string{"d"},
	Short:   "Delete a runner from the config",
	Long: `Delete a runner from the config. Args:
	- HOST: specify the host, can be an ip or domain,
	- PORT: specify the port (optional) [default=8080]

The command exit without errors if the specified runner does not exists.`,

	ValidArgs: []string{"HOST", "PORT"},
	Args:      checkHostAndPortArgs,

	Run: func(cmd *cobra.Command, args []string) {
		endpoint := parseHostAndPortFromArgs(args)
		for i, r := range cliconfig.Config.Runners {
			if r.Endpoint == endpoint {
				cliconfig.Config.Runners = append(cliconfig.Config.Runners[:i], cliconfig.Config.Runners[i+1:]...)
				color.Green("Runner removed successfully")
				cliconfig.SaveConfig()
				return
			}
		}

		color.Red("The specified runner does not exists")
	},
}
