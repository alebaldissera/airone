package workers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/alebaldissera/airone/controller/constants"
	"github.com/alebaldissera/airone/controller/types"
	"github.com/alebaldissera/airone/go-clients/runner"
	functionmanifest "github.com/alebaldissera/airone/shared-types/function-manifest"
	runnerfunctionsummary "github.com/alebaldissera/airone/shared-types/runner-function-summary"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

var NoWorkerAvailable = errors.New("no worker available")

var workers map[string]*types.Worker
var invokeChan chan *types.Invocation
var tracer = otel.GetTracerProvider().Tracer(constants.OTEL_NAME)

func CreateInvocation(ctx context.Context, f *functionmanifest.FunctionManifest, payload string) *types.Invocation {
	return &types.Invocation{
		FunctionName:      f.Name,
		FunctionImage:     f.Image,
		FunctionImageHash: f.ImageHash,
		Timeout:           f.Timeout,
		Payload:           payload,
		Context:           ctx,
		ResponseChannel:   make(chan string),
		ErrorChannel:      make(chan error),
	}
}

func SendInvocation(i *types.Invocation) {
	invokeChan <- i
}

func compareWorkersForInvocation(w1, w2 *types.Worker, invocation *types.Invocation) *types.Worker {
	if w1.WorkerSummary.Cpu > 90 || w1.WorkerSummary.Memory > 90 {
		return w2
	}

	if w2.WorkerSummary.Cpu > 90 || w2.WorkerSummary.Memory > 90 {
		return w1
	}

	preferredWorker := w1 // greedy choice

	if hash, ok := w1.WorkerSummary.FunctionsCache[invocation.FunctionImage]; ok && hash == invocation.FunctionImageHash {
		preferredWorker = w1
	}

	if hash, ok := w2.WorkerSummary.FunctionsCache[invocation.FunctionImage]; ok && hash == invocation.FunctionImageHash {
		preferredWorker = w2
	}

	if f, ok := w1.WorkerSummary.Functions[invocation.FunctionName]; ok && f.ImageHash == invocation.FunctionImageHash && f.InstancesCount > 0 {
		// No reason to continue with checks
		return w1
	}

	if f, ok := w1.WorkerSummary.Functions[invocation.FunctionName]; ok && f.ImageHash == invocation.FunctionImageHash && f.InstancesCount > 0 {
		return w1
	}

	return preferredWorker
}

func Init() {
	workers = make(map[string]*types.Worker)
	invokeChan = make(chan *types.Invocation)
	go consumeInvocations()
}

func UpdateWorker(endpoint string, statistics runnerfunctionsummary.Summary) {
	if w, ok := workers[endpoint]; ok {
		w.HeartbeatTimer.Reset(10 * time.Second) // 2 times the rate of the runner sending the heartbeat signal
		w.WorkerSummary = statistics
	} else {
		workers[endpoint] = &types.Worker{
			Endpoint: endpoint,
			HeartbeatTimer: time.AfterFunc(
				10*time.Second,
				func() {
					delete(workers, endpoint)
				},
			),
			WorkerSummary: statistics,
		}
	}
}

func consumeInvocations() {
	for {
		invocation := <-invokeChan
		numWorkers := len(workers)
		slog.Info("invocation received")

		if numWorkers == 0 {
			invocation.ErrorChannel <- errors.New("no available workers")
			slog.Error("No worker available to assign the job")
			continue // The caller should handle the timeout for the request
		} else if numWorkers == 1 {
			// Handle the case of one single worker node available
			slog.Info("there is a single runner available")
			for _, worker := range workers {
				slog.Info(fmt.Sprintf("Invoking on runner %s", worker.Endpoint))
				if invocation.Context.Err() == nil {
					go invokeFunctionOnWorker(worker, invocation)
				}
				break // just in case in the meanwhile a new worker pushes its metrics
			}
		} else {
			slog.Info("Picking two random runners")
			// Get two
			wIndex1, wIndex2 := rand.IntN(numWorkers), rand.IntN(numWorkers)
			// Ensure the two numbers are different
			for wIndex1 == wIndex2 {
				wIndex2 = rand.IntN(numWorkers)
			}

			slog.Info(fmt.Sprintf("Index 1 %d, index 2 %d", wIndex1, wIndex2))

			var w1, w2 *types.Worker

			for _, worker := range workers {
				if wIndex1 == 0 {
					w1 = worker
				}
				if wIndex2 == 0 {
					w2 = worker
				}

				wIndex1--
				wIndex2--
			}

			if invocation.Context.Err() == nil {
				assignedWorker := compareWorkersForInvocation(w1, w2, invocation)
				slog.Info(fmt.Sprintf("Invocation assigned to worker %s", assignedWorker.Endpoint))
				go invokeFunctionOnWorker(assignedWorker, invocation)
			}
		}
	}
}

func invokeFunctionOnWorker(worker *types.Worker, invocation *types.Invocation) {
	ctx, span := tracer.Start(invocation.Context, "invoke function on worker")
	defer span.End()

	endpoint := fmt.Sprintf("http://%s", worker.Endpoint)
	span.SetAttributes(attribute.String("runner-endpoint", endpoint))
	err, result := runner.InvokeFunction(endpoint, invocation.FunctionName, invocation.FunctionImage, invocation.Payload, invocation.Timeout)

	if ctx.Err() == nil {
		if err != nil {
			span.SetStatus(codes.Error, err.Error())
			invocation.ErrorChannel <- err
		} else {
			span.SetStatus(codes.Ok, "invocation successful")
			invocation.ResponseChannel <- result
		}
	}
}
