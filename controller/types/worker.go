package types

import (
	"time"

	runnerfunctionsummary "github.com/alebaldissera/airone/shared-types/runner-function-summary"
)

type Worker struct {
	Endpoint       string
	HeartbeatTimer *time.Timer
	WorkerSummary  runnerfunctionsummary.Summary
}
