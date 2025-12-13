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
	"sync"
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

	"github.com/alebaldissera/airone/runner/constants"
	invocationsmanager "github.com/alebaldissera/airone/runner/invocations-manager"
	"github.com/alebaldissera/airone/runner/observer"
)

// Function structure contains useful information and structure to manage a function
type Function struct {
	Name          string
	Address       string
	ContainerId   string
	IsReady       bool
	ReadySignal   *observer.Subject[struct{}]
	InvokeChannel chan string
	Timeout       int32
	ShutdownTimer *time.Timer
}

// Stringify a Function
func (f *Function) ToString() string {
	return fmt.Sprintf(
		"Function{\n\tName: %s\n\tContainerId: %s\n\tTimeout: %d\n}\n",
		f.Name,
		f.ContainerId,
		f.Timeout,
	)
}

var functions = make(map[string]*Function)
var startLock sync.Mutex
var dockerClient *client.Client
var dockerDisabled bool
var tracer trace.Tracer
var meter metric.Meter

// Initialize the function manager module
//
// The noDocker flag disable docker daemon connection and uses a test function that should be deployed and started manually
func Init(noDocker bool) *client.Client {
	tracer = otel.GetTracerProvider().Tracer(constants.OTEL_SERVICE_FUNCTION_MANAGER)
	meter = otel.GetMeterProvider().Meter(constants.OTEL_SERVICE_FUNCTION_MANAGER)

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
			ReadySignal:   &observer.Subject[struct{}]{},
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

		// RefreshFunction(ctx)

		return client
	}
}

// This function may be removed after a good test of the function statelessness
func RefreshFunction(ctx context.Context) {
	// reads all the function form docker and upload the local struct
	ctx, span := tracer.Start(ctx, "Refresh functions")
	defer span.End()
	span.AddEvent("Listing function")
	containers, err := dockerClient.ContainerList(context.Background(), container.ListOptions{
		All: true,
		Filters: filters.NewArgs(
			filters.Arg("label", constants.DOCKER_LABEL_FUNCTION),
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
		name := c.Labels[constants.DOCKER_LABEL_FUNCTION_NAME]

		// Parse the timeout or fallback to 30s
		timeout := func() int32 {
			if n, err := strconv.Atoi(c.Labels[constants.DOCKER_LABEL_FUNCTION_TIMEOUT]); err == nil {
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
			ReadySignal:   &observer.Subject[struct{}]{},
			InvokeChannel: nil,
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

// Start a stopped container and wait for it be be ready
func LaunchFunction(ctx context.Context, containerId, name string) error {
	tracer := otel.GetTracerProvider().Tracer("github.com/alebaldissera/airone/runner")
	ctx, span := tracer.Start(ctx, "launch function")
	defer span.End()

	span.SetAttributes(attribute.Bool("docker", !dockerDisabled))

	if dockerDisabled {
		span.SetStatus(codes.Error, "No docker available, functions cannot be launched")
		return errors.New("docker is disable, start the function manually")
	}

	// Start the container
	slog.Info(fmt.Sprintf("Start the container of function %s", name))
	span.AddEvent("starting function")
	res := make(chan error)
	ready := make(chan struct{})
	defer close(ready)

	functions[name].ReadySignal.AddObserver(ready)
	defer functions[name].ReadySignal.RemoveObserver(ready)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	go func() {
		res <- dockerClient.ContainerStart(ctx, containerId, container.StartOptions{})
	}()

	for {
		select {
		case <-ctx.Done():
			span.SetStatus(codes.Error, "function launch timeout")
			return errors.New("start container timeout")
		case err := <-res:
			if err != nil {
				span.SetStatus(codes.Error, "docker error")
				slog.ErrorContext(ctx, err.Error())
				return err
			}
		case <-ready:
			span.SetStatus(codes.Ok, "function started")
			slog.DebugContext(ctx, fmt.Sprintf("function %s launched correctly", name))
			return nil
		}
	}
}

// Register a function as ready, send a ready signal, and return the invoke channel
func RegisterFunction(ctx context.Context, name string) (<-chan string, error) {
	tracer := otel.GetTracerProvider().Tracer("github.com/alebaldissera/airone/runner")
	ctx, span := tracer.Start(ctx, "Register Function")
	defer span.End()
	slog.InfoContext(ctx, fmt.Sprintf("Registering function %s", name))
	f, ok := functions[name]
	if !ok || f == nil {
		span.SetStatus(codes.Error, "Invalid function")
		slog.Error("Invalid function")
		return nil, errors.New("Function not found")
	}
	f.IsReady = true
	f.ReadySignal.Notify(struct{}{})
	f.InvokeChannel = make(chan string)
	span.SetStatus(codes.Ok, "Function registered successfully")
	return f.InvokeChannel, nil
}

func DeRegisterFunction(ctx context.Context, name string) {
	tracer := otel.GetTracerProvider().Tracer("github.com/alebaldissera/airone/runner")
	ctx, span := tracer.Start(ctx, "DeRegister Function")
	defer span.End()
	slog.InfoContext(ctx, fmt.Sprintf("DeRegistering function %s", name))
	f := functions[name]
	close(f.InvokeChannel)
	f.IsReady = false
	f.InvokeChannel = nil
	span.SetStatus(codes.Ok, "Function deregistered")
}

func LookupDockerContainer(ctx context.Context, name string) (*Function, error) {
	ctx, span := tracer.Start(ctx, "Refresh functions")
	defer span.End()

	span.AddEvent("Listing function")
	containers, err := dockerClient.ContainerList(ctx, container.ListOptions{
		All: true,
		Filters: filters.NewArgs(
			filters.Arg("label", constants.DOCKER_LABEL_FUNCTION),
			filters.Arg("label", fmt.Sprintf("%s=%s", constants.DOCKER_LABEL_FUNCTION_NAME, name)),
		),
	})

	if err != nil {
		span.SetStatus(codes.Error, "Unable to read container list")
		slog.ErrorContext(ctx, fmt.Sprintf("Unable to read container list\n%s", err.Error()))
		log.Fatalln("Unable to read container list", err)
	}

	if len(containers) != 1 {
		span.SetStatus(codes.Error, "No matching container found")
		slog.ErrorContext(ctx, fmt.Sprintf("No matching container found. Found %d container(s)", len(containers)))
		return nil, errors.New("unable to read container list")
	}

	timeout, err := strconv.Atoi(containers[0].Labels[constants.DOCKER_LABEL_FUNCTION_TIMEOUT])
	if err != nil {
		timeout = 30
		slog.ErrorContext(ctx, "unable to parse timeout, fallback to default")
	}

	functions[name] = &Function{
		Name:          name,
		Address:       "",
		ContainerId:   containers[0].ID,
		IsReady:       false,
		ReadySignal:   &observer.Subject[struct{}]{},
		InvokeChannel: nil,
		Timeout:       int32(timeout),
		ShutdownTimer: nil,
	}

	return functions[name], nil
}

func InvokeFunction(ctx context.Context, name, id, payload string) (int32, error) {
	ctx, span := tracer.Start(ctx, "invoke function")
	defer span.End()

	span.SetAttributes(attribute.String("function_name", name))

	// Lock the memory access so that the maps of running function is consistent on all goroutines
	startLock.Lock()
	f, ok := functions[name]
	if !ok || f == nil {
		if function, err := LookupDockerContainer(ctx, name); err != nil {
			span.SetStatus(codes.Error, "function not found")
			slog.ErrorContext(ctx, fmt.Sprintf("No function called %s found", name))
			return -1, errors.New("function not found")
		} else {
			f = function
		}
	}
	startLock.Unlock()

	if !f.IsReady {
		slog.InfoContext(ctx, "Launching function "+name)
		if err := LaunchFunction(ctx, f.ContainerId, f.Name); err != nil {
			delete(functions, name)
			return -1, err
		}
		go shutdownFunction(ctx, f) // Launch or reset the shutdown routine
	} else {
		f.ShutdownTimer.Reset(1 * time.Minute)
		slog.InfoContext(ctx, fmt.Sprintf("Resetting shutdown timer for function %s", f.Name))
	}

	event, _ := json.Marshal(invocationsmanager.InvocationEvent{
		Id:      id,
		Payload: payload,
	})

	slog.InfoContext(ctx, fmt.Sprintf("Sending invoke event for function %s", f.Name))

	if f.InvokeChannel == nil {
		slog.ErrorContext(ctx, "No listener for function "+f.Name)
		return -1, errors.New("no listener for function " + f.Name)
	}

	f.InvokeChannel <- string(event)

	slog.InfoContext(ctx, fmt.Sprintf("Sent invoke event for function %s", f.Name))

	return f.Timeout, nil
}

func shutdownFunction(ctx context.Context, f *Function) {
	ctx, span := tracer.Start(ctx, "shutdown function")
	defer span.End()

	if f.ShutdownTimer != nil {
		span.AddEvent("reset timer")
		slog.InfoContext(ctx, fmt.Sprintf("Resetting shutdown timer for function %s", f.Name))
		f.ShutdownTimer.Reset(1 * time.Minute)
		return
	}

	slog.InfoContext(ctx, fmt.Sprintf("Starting shutdown timer for function %s", f.Name))
	f.ShutdownTimer = time.NewTimer(1 * time.Minute)

	// Wait for the timer to tick
	<-f.ShutdownTimer.C
	slog.InfoContext(ctx, fmt.Sprintf("Shutdown timer for function %s has ticked, stopping the container", f.Name))
	f.IsReady = false
	dockerClient.ContainerStop(context.Background(), f.ContainerId, container.StopOptions{})
	delete(functions, f.Name)
	span.SetStatus(codes.Ok, "container stopped")
}

func ToList() iter.Seq[*Function] {
	return maps.Values(functions)
}
