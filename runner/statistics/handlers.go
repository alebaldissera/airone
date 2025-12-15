package statistics

import (
	"encoding/json"
	"net/http"

	funcmanager "github.com/alebaldissera/airone/runner/func-manager"
	"github.com/alebaldissera/airone/runner/types"
)

func GetStatistics(res http.ResponseWriter, req *http.Request) {
	cpuChan := make(chan float64)
	memChan := make(chan float64)
	totInstancesChan := make(chan int)
	functionsChan := make(chan map[string]types.InstanceSummary)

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

	stats := types.Summary{
		TotalInstances: <-totInstancesChan,
		Functions:      <-functionsChan,
		Cpu:            <-cpuChan,
		Memory:         <-memChan,
	}

	out, err := json.Marshal(stats)

	if err != nil {
		res.WriteHeader(500)
		res.Write([]byte("Internal server error"))
		return
	}

	res.WriteHeader(200)
	res.Write(out)
}
