package config

import (
	"encoding/json"
	"fmt"
	"os"

	cliconfig "github.com/alebaldissera/airone/cli/cli-config"
	"github.com/alebaldissera/airone/cli/types"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	initFlag bool
	force    bool

	configRoot = &cobra.Command{
		Use:   "config",
		Short: "Manage runner config options",

		RunE: func(cmd *cobra.Command, args []string) error {
			if initFlag {
				fmt.Println("Creating a new configuration file")
				cliconfig.Config = types.Config{
					Runners:     map[string]types.RunnerConfig{},
					Controllers: map[string]types.ControllerConfig{},
				}

				if err := cliconfig.SaveConfig(); err == nil {
					color.Green("Configuration file created")
				}
			} else {
				configPath, err := cliconfig.GetDefaultConfigFilePath()
				if err != nil {
					return err
				}

				file, err := os.Open(configPath)
				if err != nil {
					return err
				}
				defer file.Close()

				conf := &types.Config{}

				decoder := json.NewDecoder(file)
				if err := decoder.Decode(conf); err != nil {
					color.Red("Unable to read configuration file")
					return err
				}

				color.Green("Config OK!")
			}
			return nil
		},
	}
)

func GetConfigCommand() *cobra.Command {
	configRoot.Flags().BoolVarP(&initFlag, "init", "i", false, "Init an empty configuration file")
	configRoot.AddCommand(runner)

	addRunner.Flags().BoolVarP(&force, "force", "f", false, "Force the operation")
	runner.AddCommand(addRunner)
	runner.AddCommand(delRunner)

	configRoot.AddCommand(controller)
	controller.AddCommand(addController)
	controller.AddCommand(delController)

	return configRoot
}
