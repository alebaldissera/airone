package statistics

import (
	"fmt"

	"github.com/alebaldissera/airone/runner/config"
	funcmanager "github.com/alebaldissera/airone/runner/func-manager"
	runnerfunctionsummary "github.com/alebaldissera/airone/shared-types/runner-function-summary"
)

func GetStatistics() runnerfunctionsummary.Summary {
	cpuChan := make(chan float64)
	memChan := make(chan float64)
	totInstancesChan := make(chan int)
	functionsChan := make(chan map[string]runnerfunctionsummary.InstanceSummary)
	functionsCacheChan := make(chan map[string]string)

	go func() {
		functionsChan <- funcmanager.GetFunctionsSummary()
	}()

	go func() {
		totInstancesChan <- funcmanager.CountRunningInstances()
	}()

	go func() {
		cpu, _ := readCPUStat()
		cpuChan <- cpu
	}()

	go func() {
		mem, _ := readMemStat()
		memChan <- mem
	}()

	go func() {
		functionsCacheChan <- funcmanager.GetImages()
	}()

	stats := runnerfunctionsummary.Summary{
		RunnerHostname: fmt.Sprintf("%s:%d", config.Config().ControllerHost, config.Config().Port),
		TotalInstances: <-totInstancesChan,
		Functions:      <-functionsChan,
		Cpu:            <-cpuChan,
		Memory:         <-memChan,
		FunctionsCache: <-functionsCacheChan,
	}

	return stats
}
