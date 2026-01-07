package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/alebaldissera/airone/controller/workers"
	runnerfunctionsummary "github.com/alebaldissera/airone/shared-types/runner-function-summary"
)

func PushFeedbackHandler(res http.ResponseWriter, req *http.Request) {
	slog.Debug("Receiving metrics from runner")

	var runnerStats runnerfunctionsummary.Summary
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&runnerStats)

	if err != nil {
		res.WriteHeader(400)
		res.Write([]byte("Invalid body"))
		slog.Error("unable to decode body")
		return
	}

	workers.UpdateWorker(runnerStats.RunnerHostname, runnerStats)
	res.WriteHeader(204)
}
