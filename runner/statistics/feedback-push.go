package statistics

import (
	"log/slog"
	"time"

	controller "github.com/alebaldissera/airone/go-clients/controller"
	"github.com/alebaldissera/airone/runner/config"
)

// Start an infinite loop that sends statistics to the controller
func FeedbackPush() {
	for {
		stats := GetStatistics()
		controllerEndpoint := config.Config().ControllerEndpoint

		if err := controller.PushWorkerStatistics(controllerEndpoint, stats); err != nil {
			slog.Error(err.Error())
		}

		// An arbitrary timeout of 5 seconds
		time.Sleep(5 * time.Second)
	}
}
