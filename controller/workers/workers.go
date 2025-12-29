package workers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/alebaldissera/airone/controller/constants"
	"github.com/alebaldissera/airone/controller/db"
	"github.com/alebaldissera/airone/controller/types"
	"github.com/alebaldissera/airone/controller/utils"
	"github.com/alebaldissera/airone/go-clients/runner"
	runnerfunctionsummary "github.com/alebaldissera/airone/shared-types/runner-function-summary"
	runnermanifest "github.com/alebaldissera/airone/shared-types/runner-manifest"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

var workers []*types.Worker

func mapSummaryToWorker(manifest *runnermanifest.RunnerManifest, summary *runnerfunctionsummary.Summary) types.Worker {
	return types.Worker{
		Manifest: *manifest,
		UsageStatistics: struct {
			CPU              float64
			RAM              float64
			RunningInstances int
		}{
			CPU: summary.Cpu,
			RAM: summary.Memory,
			RunningInstances: utils.IfEval(
				summary.Functions != nil,
				func() int { return len(summary.Functions) },
				func() int { return 0 },
			),
		},
	}
}

func checkRunnerConnection(ctx context.Context, manifest *runnermanifest.RunnerManifest) *types.Worker {
	endpoint := runner.GetEndpoint(manifest.Host, manifest.Port)
	if err := runner.CheckConnection(endpoint); err == nil {
		if err, summary := runner.GetSummary(endpoint); err == nil {
			worker := mapSummaryToWorker(manifest, summary)
			return &worker
		} else {
			slog.ErrorContext(ctx, err.Error())
		}
	} else {
		slog.ErrorContext(ctx, err.Error())
	}

	return nil
}

func HealthCheckLoop(ctx context.Context) {
	for {
		ctx, span := otel.GetTracerProvider().Tracer(constants.OTEL_NAME).Start(ctx, "health check loop")
		if runners, err := db.Database.ListRunners(ctx); err == nil {
			workers = utils.Filter(
				utils.ParallelMap(runners, func(runner *runnermanifest.RunnerManifest) *types.Worker {
					return checkRunnerConnection(ctx, runner)
				}),
				func(i *types.Worker) bool {
					return i != nil
				},
			)
			slog.InfoContext(ctx, fmt.Sprintf("found %d runners online", len(workers)))
			span.SetStatus(codes.Ok, "health check completed")
		} else {
			span.SetStatus(codes.Error, "unable to complete health check")
			slog.ErrorContext(ctx, err.Error())
		}
		span.End()
		// wait for the next loop
		time.Sleep(15 * time.Second)
	}
}
