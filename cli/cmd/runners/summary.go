package runners

import (
	"strconv"

	cliconfig "github.com/alebaldissera/airone/cli/cli-config"
	runnerclient "github.com/alebaldissera/airone/cli/runner-client"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var summaryCommand = &cobra.Command{
	Use:     "summary",
	Aliases: []string{"s"},
	Short:   "Get a summary from all registered runners",

	Run: func(cmd *cobra.Command, args []string) {
		runners := cliconfig.Config.Runners
		for _, r := range runners {
			spinner, _ := pterm.DefaultSpinner.Start("Loading summary for runner " + r.Endpoint)

			err, summary := runnerclient.GetSummary(r.Endpoint)

			if err != nil {
				spinner.Fail(err.Error())
			} else {
				spinner.Success()
				tableData := pterm.TableData{
					{"Runner summary"},
					{"Total running functions", strconv.Itoa(len(summary.Functions))},
					{"Total running instances", strconv.Itoa(summary.TotalInstances)},
					{"CPU Usage", strconv.FormatFloat(summary.Cpu, 'f', 2, 64)},
					{"RAM Usage", strconv.FormatFloat(summary.Memory, 'f', 2, 64)},
				}
				pterm.DefaultTable.WithBoxed().WithHasHeader().WithHeaderRowSeparator("-").WithData(tableData).Render()

				tableData = pterm.TableData{
					{"Function", "Instances count", "Image", "Memory", "Timeout"},
				}

				for functionName, instanceSummary := range summary.Functions {
					tableData = append(tableData, []string{
						functionName,
						strconv.Itoa(instanceSummary.InstancesCount),
						instanceSummary.ImageName,
						strconv.Itoa(instanceSummary.MemoryBytes/1024/1024) + "MiB",
						strconv.Itoa(instanceSummary.Timeout) + "S",
					})
				}

				pterm.DefaultTable.WithBoxed().WithHasHeader().WithHeaderRowSeparator("-").WithData(tableData).Render()
			}
		}
	},
}
