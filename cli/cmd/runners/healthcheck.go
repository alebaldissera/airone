package runners

import (
	"sync"

	cliconfig "github.com/alebaldissera/airone/cli/cli-config"
	runnerclient "github.com/alebaldissera/airone/cli/runner-client"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var heathCheckCommand = &cobra.Command{
	Use:     "healthcheck",
	Aliases: []string{"h"},
	Short:   "Run an healthcheck on all registered runners",
	Run: func(cmd *cobra.Command, args []string) {
		runners := cliconfig.Config.Runners
		multi := pterm.DefaultMultiPrinter

		var wg sync.WaitGroup
		f := []func(){}
		for _, r := range runners {
			spinner, _ := pterm.DefaultSpinner.WithWriter(multi.NewWriter()).Start("HealthCheck " + r.Endpoint)
			f = append(f, func() {
				err := runnerclient.CheckConnection(r.Endpoint)
				if err == nil {
					spinner.Success(r.Endpoint + " is online")
				} else {
					spinner.Fail(r.Endpoint + " is offline")
				}
				wg.Done()
			})
		}

		multi.Start()

		wg.Add(len(f))
		for _, f := range f {
			go f()
		}
		wg.Wait()
		multi.Stop()
	},
}
