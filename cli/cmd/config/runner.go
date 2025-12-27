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
	if len(args) == 3 {
		port = args[2]
	}

	endpoint := fmt.Sprintf("http://%s:%s", args[1], port)
	return endpoint
}

func checkHostAndPortArgs(cmd *cobra.Command, args []string) error {
	if err := cobra.RangeArgs(2, 3)(cmd, args); err != nil {
		return err
	}

	if len(args) == 3 {
		if _, err := strconv.Atoi(args[2]); err != nil {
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
	- NAME: specify a friendly name,
	- HOST: specify the host, can be an ip or domain,
	- PORT: specify the port (optional) [default=8080]

The command exit without errors if the specified runner already exists.`,

	ValidArgs: []string{"NAME", "HOST", "PORT"},

	Args: checkHostAndPortArgs,

	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		endpoint := parseHostAndPortFromArgs(args)
		err := runnerclient.CheckConnection(endpoint)

		if err != nil && !force {
			color.Red("Unable to connect to the remote runner")
			return
		}

		for n, r := range cliconfig.Config.Runners {
			if name == n {
				color.Yellow("A runner with the same name already exists, please choose a different name.")
			}
			if r.Endpoint == endpoint {
				color.Yellow("A runner with the same host and port already exists")
				return
			}
		}

		cliconfig.Config.Runners[name] = types.RunnerConfig{
			Endpoint: endpoint,
		}

		cliconfig.SaveConfig()
		color.Green("Runner added successfully")
	},
}

var delRunner = &cobra.Command{
	Use:     "delete [NAME]",
	Aliases: []string{"d"},
	Short:   "Delete a runner from the config",
	Long: `Delete a runner from the config. Args:
	- NAME: runner's name

The command exit without errors if the specified runner does not exists.`,

	ValidArgs: []string{"NAME"},
	Args:      cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		if _, ok := cliconfig.Config.Runners[name]; ok {
			delete(cliconfig.Config.Runners, name)
			if err := cliconfig.SaveConfig(); err != nil {
				color.Red("Unable to save the config file")
			}
			return
		}
		color.Red("The specified runner does not exists")
	},
}
