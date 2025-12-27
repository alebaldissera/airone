package controller

import (
	"fmt"

	cliconfig "github.com/alebaldissera/airone/cli/cli-config"
	controllerclient "github.com/alebaldissera/airone/cli/controller-client"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var listRunners = &cobra.Command{
	Use:     "list",
	Aliases: []string{"l"},
	Short:   "List controller runners",
	Run: func(cmd *cobra.Command, args []string) {
		spinner, _ := pterm.DefaultSpinner.Start("Loading runners")
		if controllerName == nil || *controllerName == "" {
			spinner.Fail("No controller specified")
			return
		}

		controller, ok := cliconfig.Config.Controllers[*controllerName]
		if !ok {
			spinner.Fail("The specified controller does not exists.")
			return
		}

		runners, err := controllerclient.ListControllerRunners(controller.Endpoint)

		if err != nil {
			spinner.Fail("Unable to fetch runners")
			fmt.Println(err)
			return
		}

		spinner.Success()
		tableData := pterm.TableData{[]string{"ID", "Host", "Port"}}
		for _, r := range runners {
			tableData = append(tableData, []string{r.ID, r.Host, fmt.Sprintf("%d", r.Port)})
		}

		pterm.DefaultTable.WithBoxed().WithHasHeader().WithHeaderRowSeparator("-").WithData(tableData).Render()
	},
}

func getListRunnerCommand() *cobra.Command {
	return listRunners
}
