package funcmanager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"log"
	"log/slog"
	"maps"
	"strconv"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
	"github.com/fatih/color"
	"github.com/rodaine/table"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	invocationsmanager "github.com/alebaldissera/functions-orchestrator/runner/invocations-manager"
)

type Function struct {
	Name          string
	Address       string
	ContainerId   string
	IsReady       bool
	InvokeChannel chan string
	Timeout       int32
	ShutdownTimer *time.Timer
}

func (f *Function) ToString() string {
	return fmt.Sprintf(
		"Function{\n\tName: %s\n\tContainerId: %s\n\tTimeout: %d\n}\n",
		f.Name,
		f.ContainerId,
		f.Timeout,
	)
}

var functions = make(map[string]*Function)
var dockerClient *client.Client
var dockerDisabled bool
var tracer trace.Tracer
var meter metric.Meter

func Init(noDocker bool) *client.Client {
	tracer = otel.GetTracerProvider().Tracer("Function manager")
	meter = otel.GetMeterProvider().Meter("Function Manager")

	ctx, span := tracer.Start(context.Background(), "Init module")
	defer span.End()

	dockerDisabled = noDocker
	clear(functions)
	span.SetAttributes(attribute.Bool("Docker", !noDocker))

	if noDocker {
		slog.InfoContext(ctx, "Init with test function")
		// Load a test function that does not run on dockers
		functions["test"] = &Function{
			Name:          "test",
			Address:       "",
			ContainerId:   "",
			IsReady:       false,
			InvokeChannel: make(chan string),
			Timeout:       30,
		}
		span.SetStatus(codes.Ok, "Function init completed with test function")
		return nil
	} else {
		slog.InfoContext(ctx, "Connecting to docker daemon")
		span.AddEvent("Connecting to docker daemon")
		client, err := client.NewClientWithOpts(client.FromEnv)

		if err != nil {
			span.SetStatus(codes.Error, "Unable to connect to docker daemon")
			slog.ErrorContext(ctx, "Unable to open docker client", err)
			log.Panicln("Unable to open docker client", err)
		}

		dockerClient = client
		span.End()

		RefreshFunction(ctx)

		return client
	}
}

func RefreshFunction(ctx context.Context) {
	// reads all the function form docker and upload the local struct
	_, span := tracer.Start(ctx, "Refresh functions")
	defer span.End()
	span.AddEvent("Listing function")
	containers, err := dockerClient.ContainerList(context.Background(), container.ListOptions{
		All: true,
		Filters: filters.NewArgs(
			filters.Arg("label", "com.github.alebaldissera.functions-orchestrator.function"),
		),
	})

	if err != nil {
		span.SetStatus(codes.Error, "Unable to read container list")
		slog.ErrorContext(ctx, fmt.Sprintf("Unable to read container list\n%s", err.Error()))
		log.Fatalln("Unable to read container list", err)
	}

	span.SetAttributes(attribute.Int("Found containers", len(containers)))
	slog.InfoContext(ctx, fmt.Sprintf("Found %d functions\n", len(containers)))

	tbl := table.New("Name", "Timeout (s)", "ContainerID")

	tbl.WithHeaderFormatter(func(format string, vals ...interface{}) string {
		c := color.New(color.FgHiBlue).Add(color.Underline)
		return c.Sprintf(format, vals...)
	})

	tbl.WithFirstColumnFormatter(func(format string, vals ...interface{}) string {
		c := color.RGB(201, 100, 6)
		return c.Sprintf(format, vals...)
	})

	for _, c := range containers {
		name := c.Labels["com.github.alebaldissera.functions-orchestrator.name"]

		// Parse the timeout or fallback to 30s
		timeout := func() int32 {
			if n, err := strconv.Atoi(c.Labels["com.github.alebaldissera.functions-orchestrator.timeout"]); err == nil {
				return int32(n)
			} else {
				return 30
			}
		}()

		uuid := c.ID
		functions[name] = &Function{
			Name:          name,
			Address:       "",
			ContainerId:   uuid,
			IsReady:       false,
			InvokeChannel: make(chan string),
			Timeout:       timeout,
			ShutdownTimer: nil,
		}

		tbl.AddRow(name, timeout, uuid)
	}
	counter, _ := meter.Int64Counter("Function registered")
	counter.Add(ctx, int64(len(containers)))

	span.SetStatus(codes.Ok, "Function refreshing completed")
	tbl.Print()
}

func LaunchFunction(containerId, name string) error {
	if dockerDisabled {
		return errors.New("docker is disable, start the function manually")
	}

	// Start the container
	log.Println("Start the container of function", name)
	res := make(chan error)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		res <- dockerClient.ContainerStart(ctx, containerId, container.StartOptions{})
	}()

	select {
	case <-ctx.Done():
		return errors.New("unable to start container")
	case err := <-res:
		return err
	}
}

func RegisterFunction(name string) (<-chan string, error) {
	log.Println("Registering function", name)
	f, ok := functions[name]
	if !ok || f == nil {
		log.Println("Invalid function")
		return nil, errors.New("Function not found")
	}
	f.IsReady = true
	return f.InvokeChannel, nil
}

func DeRegisterFunction(name string) {
	log.Println("DeRegistering function", name)
	f := functions[name]
	f.IsReady = false
}

func InvokeFunction(name, id, payload string) (int32, error) {
	f := functions[name]
	if !f.IsReady {
		if err := LaunchFunction(f.ContainerId, f.Name); err != nil {
			return -1, err
		}
		go shutdownFunction(f) // Launch or reset the shutdown routine
	} else {
		f.ShutdownTimer.Reset(1 * time.Minute)
		log.Println("Resetting shutdown timer for function", f.Name)
	}

	event, _ := json.Marshal(invocationsmanager.InvocationEvent{
		Id:      id,
		Payload: payload,
	})

	f.InvokeChannel <- string(event)

	return f.Timeout, nil
}

func shutdownFunction(f *Function) {
	if f.ShutdownTimer != nil {
		log.Printf("Resetting shutdown timer for function %s\n", f.Name)
		f.ShutdownTimer.Reset(1 * time.Minute)
		return
	}

	log.Printf("Starting shutdown timer for function %s\n", f.Name)
	f.ShutdownTimer = time.NewTimer(1 * time.Minute)

	// Wait for the timer to tick
	<-f.ShutdownTimer.C
	log.Printf("Shutdown timer for function %s has ticked, stopping the container\n", f.Name)
	f.IsReady = false
	dockerClient.ContainerStop(context.Background(), f.ContainerId, container.StopOptions{})
}

func ToList() iter.Seq[*Function] {
	return maps.Values(functions)
}
