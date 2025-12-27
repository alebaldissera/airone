package config

import (
	cliconfig "github.com/alebaldissera/airone/cli/cli-config"
	"github.com/alebaldissera/airone/cli/types"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var controller = &cobra.Command{
	Use:     "controller",
	Aliases: []string{"c"},
	Short:   "Manage controllers",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return cliconfig.ReadConfig()
	},
}

var addController = &cobra.Command{
	Use:     "add [NAME] [HOST] [PORT]",
	Aliases: []string{"a"},
	Short:   "Add a new controller to config",
	Long: `Add a new controller to config. Args:
	- NAME: specify a friendly name,
	- HOST: specify the host, can be an ip or domain,
	- PORT: specify the port (optional) [default=8080]

The command exit without errors if the specified controller already exists.`,

	ValidArgs: []string{"NAME", "HOST", "PORT"},

	Args: checkHostAndPortArgs,

	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		endpoint := parseHostAndPortFromArgs(args)
		// err := runnerclient.CheckConnection(endpoint)

		// if err != nil && !force {
		// 	color.Red("Unable to connect to the remote controller")
		// 	return
		// }

		for n, r := range cliconfig.Config.Controllers {
			if name == n {
				color.Yellow("A controller with the same name already exists, please choose a different name.")
				return
			}
			if r.Endpoint == endpoint {
				color.Yellow("A controller with the same host and port already exists")
				return
			}
		}

		cliconfig.Config.Controllers[name] = types.ControllerConfig{
			Endpoint: endpoint,
		}

		cliconfig.SaveConfig()
		color.Green("Controller added successfully")
	},
}

var delController = &cobra.Command{
	Use:     "delete [NAME]",
	Aliases: []string{"d"},
	Short:   "Delete a controller from the config",
	Long: `Delete a controller from the config. Args:
	- NANE: specify the name

The command exit without errors if the specified controller does not exists.`,

	ValidArgs: []string{"NAME"},
	Args:      cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		if _, ok := cliconfig.Config.Controllers[name]; ok {
			delete(cliconfig.Config.Controllers, name)
			if err := cliconfig.SaveConfig(); err != nil {
				color.Red("Unable to save the config file")
			}
			return
		}
		color.Red("The specified controller does not exists")
	},
}
