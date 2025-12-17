package runners

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	cliconfig "github.com/alebaldissera/airone/cli/cli-config"
	runnerclient "github.com/alebaldissera/airone/cli/runner-client"
	"github.com/gookit/color"
	"github.com/spf13/cobra"
)

var payload string
var timeout int
var runner string

var positioal cobra.PositionalArgs

var invokeCommand = &cobra.Command{
	Use:     "invoke [NAME] [IMAGE]",
	Aliases: []string{"i"},
	Short:   "Invoke a function given the name and the image",
	Long: `Invoke a function on a runner

Arguments:
	NAME	An arbitrary name for the function
	IMAGE	The image URL of the function

You can specify an optional payload and timeout for the function.
With the flag --runner you can specify a runner, if not a random registered runner is used instead.
	`,

	Args: cobra.ExactArgs(2),

	Run: func(cmd *cobra.Command, args []string) {
		name, image := args[0], args[1]

		err, endpoint := getRunner()
		if err != nil {
			color.Redf("%s\n", err.Error())
			return
		}

		err, result := runnerclient.InvokeFunction(endpoint, name, image, payload, timeout)
		if err != nil {
			color.Redf("%s]\n", err.Error())
			return
		}

		fmt.Println(result)
	},
}

func getRunner() (error, string) {
	if runner == "" {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		i := r.Int() % len(cliconfig.Config.Runners)

		return nil, cliconfig.Config.Runners[i].Endpoint
	}

	parts := strings.Split(runner, ":")
	if len(parts) == 1 {
		runner = runner + ":8080"
	}

	if !strings.HasPrefix(runner, "http://") {
		runner = "http://" + runner
	}

	for _, r := range cliconfig.Config.Runners {
		if r.Endpoint == runner {
			return nil, runner
		}
	}

	return errors.New("unable to find the specified runner"), ""
}

func getInvokeCommand() *cobra.Command {
	invokeCommand.Flags().StringVarP(&payload, "payload", "p", "", "Optional string serialized payload")
	invokeCommand.Flags().IntVarP(&timeout, "timeout", "t", 30, "Function timeout in seconds")
	invokeCommand.Flags().StringVarP(&runner, "runner", "r", "", "Optional specific runner, a random runner is used if not specified")

	return invokeCommand
}
