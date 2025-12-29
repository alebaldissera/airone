package workers

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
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

var NoWorkerAvailable = errors.New("no worker available")
var workers []*types.Worker
var lock sync.Mutex

func workerSorter(a, b *types.Worker) int {
	if a.UsageStatistics.CPU > 90 || a.UsageStatistics.RAM > 90 {
		return 1
	}
	return (a.UsageStatistics.RunningInstances + int(a.UsageStatistics.CPU) + int(a.UsageStatistics.RAM)) - (b.UsageStatistics.RunningInstances + int(b.UsageStatistics.CPU) + int(b.UsageStatistics.RAM))
}

func mapSummaryToWorker(manifest *runnermanifest.RunnerManifest, summary *runnerfunctionsummary.Summary) types.Worker {
	return types.Worker{
		Manifest: *manifest,
		UsageStatistics: struct {
			CPU              float64
			RAM              float64
			RunningInstances int
		}{
			CPU:              summary.Cpu,
			RAM:              summary.Memory,
			RunningInstances: summary.TotalInstances,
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

// Health check all the runners and sort them form the lowest usage to the highest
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
			slices.SortFunc(workers, workerSorter)
			// slog.InfoContext(ctx, fmt.Sprintf("found %d runners online", len(workers)))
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

// Get the worker with the lowest usage
func GetWorker() (*types.Worker, error) {
	lock.Lock()
	defer lock.Unlock()
	if len(workers) == 0 {
		return nil, NoWorkerAvailable
	}
	go func() {
		workers[0].UsageStatistics.RunningInstances += 1
		slices.SortFunc(workers, workerSorter)
	}()

	return workers[0], nil
}
