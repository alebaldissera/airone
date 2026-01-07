package funcmanager

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	golog "log"
	"log/slog"
	"maps"
	"sync"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/google/uuid"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"

	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/alebaldissera/airone/runner/config"
	"github.com/alebaldissera/airone/runner/constants"
	invocationsmanager "github.com/alebaldissera/airone/runner/invocations-manager"
	"github.com/alebaldissera/airone/runner/observer"
	otel_setup "github.com/alebaldissera/airone/runner/otel-setup"
	"github.com/alebaldissera/airone/runner/types"
	runnerfunctionsummary "github.com/alebaldissera/airone/shared-types/runner-function-summary"
)

// Function structure contains useful information and structure to manage a function
type Function struct {
	Name           string
	Timeout        int32
	ImageName      string
	FunctionPool   map[string]*FunctionInstance
	Context        context.Context
	LoggerProvider *sdklog.LoggerProvider
}

type FunctionInstance struct {
	sync.Mutex
	Id            string
	FunctionName  string
	ContainerId   string
	IsReady       bool
	ReadySignal   *observer.Subject[struct{}]
	InvokeChannel chan string
	ShutdownTimer *time.Timer
}

var functions = make(map[string]*Function)
var startLock sync.Mutex
var dockerClient *client.Client
var tracer trace.Tracer
var meter metric.Meter

// Initialize the function manager module
func Init() *client.Client {
	tracer = otel.GetTracerProvider().Tracer(constants.OTEL_SERVICE_FUNCTION_MANAGER)
	meter = otel.GetMeterProvider().Meter(constants.OTEL_SERVICE_FUNCTION_MANAGER)

	ctx, span := tracer.Start(context.Background(), "Init module")
	defer span.End()

	clear(functions)
	slog.InfoContext(ctx, "Connecting to docker daemon")
	span.AddEvent("Connecting to docker daemon")
	client, err := client.NewClientWithOpts(client.FromEnv)

	if err != nil {
		span.SetStatus(codes.Error, "Unable to connect to docker daemon")
		slog.ErrorContext(ctx, "Unable to open docker client", err)
		golog.Panicln("Unable to open docker client", err)
	}

	dockerClient = client

	return dockerClient
}

// Instantiate a new function and save into the functions temporary store
func instantiateFunction(manifest *types.FunctionManifest) *Function {
	context := context.Background()

	rs, _ := resource.New(
		context,
		resource.WithAttributes(
			semconv.ServiceNamespace(constants.OTEL_FUNCTION_SERVICE_NAMESPACE),
			semconv.ServiceName(manifest.FunctionName),
			semconv.ServiceInstanceID(manifest.ImageName),
		),
	)
	loggerProvider, _ := otel_setup.NewLoggerProvider(rs)

	f := &Function{
		Name:           manifest.FunctionName,
		ImageName:      manifest.ImageName,
		Timeout:        manifest.Timeout,
		FunctionPool:   make(map[string]*FunctionInstance),
		Context:        context,
		LoggerProvider: loggerProvider,
	}

	functions[manifest.FunctionName] = f

	return f
}

func (f *Function) CreateInstance(ctx context.Context) (*FunctionInstance, error) {
	ctx, span := tracer.Start(ctx, "create function instance")
	defer span.End()

	id := uuid.New().String()

	span.AddEvent("checking for local image")

	// Check if the image is already present locally to avoid unnecessary pulls.
	images, err := dockerClient.ImageList(ctx, image.ListOptions{
		Filters: filters.NewArgs(filters.Arg("reference", f.ImageName)),
	})
	if err != nil {
		span.SetStatus(codes.Error, "failed to list local images")
		return nil, fmt.Errorf("failed to list local images: %w", err)
	}

	if len(images) == 0 {
		span.AddEvent("image not found locally, pulling from registry")
		slog.InfoContext(ctx, "Pulling image", "image", f.ImageName)
		pullResp, err := dockerClient.ImagePull(ctx, f.ImageName, image.PullOptions{})
		if err != nil {
			span.SetStatus(codes.Error, "unable to pull image")
			return nil, fmt.Errorf("failed to pull image %s: %w", f.ImageName, err)
		}
		defer pullResp.Close()

		// Wait for the pull to complete by draining the response body.
		// This is important to ensure the image is downloaded before we proceed.
		_, err = io.Copy(io.Discard, pullResp)
		if err != nil {
			span.SetStatus(codes.Error, "failed while reading image pull response")
			return nil, fmt.Errorf("failed to read image pull response: %w", err)
		}

		span.AddEvent("image pulled successfully")
	} else {
		span.AddEvent("image already present locally")
		slog.InfoContext(ctx, "Image is already present locally", "image", f.ImageName)
	}

	span.AddEvent("creating container")
	containerConf := &container.Config{
		Env: []string{
			fmt.Sprintf("INSTANCE_ID=%s", id),
			fmt.Sprintf("FUNCTION_NAME=%s", f.Name),
			fmt.Sprintf("HOST=%s", config.Config().Host),
			fmt.Sprintf("PORT=%d", config.Config().Port),
		},
		Image: f.ImageName,
		Labels: map[string]string{
			"--airone-managed":          "",
			"--airone-function-name":    f.Name,
			"--airone-function-timeout": fmt.Sprintf("%d", f.Timeout),
		},
	}

	hostConf := &container.HostConfig{
		AutoRemove: true,
		Resources: container.Resources{
			Memory:    128 * 1024 * 1024, // 128 MB by default
			CPUShares: 1,
		},
	}
	networkConf := &network.NetworkingConfig{}
	platformConf := &v1.Platform{}
	containerName := fmt.Sprintf("%s-%s", f.Name, uuid.New().String())
	container, err := dockerClient.ContainerCreate(ctx, containerConf, hostConf, networkConf, platformConf, containerName)

	if err != nil {
		span.SetStatus(codes.Error, "unable to create container")
		return nil, err
	}

	span.AddEvent("container created")

	instance := &FunctionInstance{
		Id:            id,
		ContainerId:   container.ID,
		FunctionName:  f.Name,
		IsReady:       false,
		ReadySignal:   &observer.Subject[struct{}]{},
		InvokeChannel: nil,
		ShutdownTimer: nil,
	}
	f.FunctionPool[id] = instance

	return instance, nil
}

func (i *FunctionInstance) Execute(ctx, streamContext context.Context, loggerProvider *sdklog.LoggerProvider) error {
	tracer := otel.GetTracerProvider().Tracer("github.com/alebaldissera/airone/runner")
	ctx, span := tracer.Start(ctx, "launch function")
	defer span.End()

	res := make(chan error)
	ready := make(chan struct{})
	defer close(ready)

	i.ReadySignal.AddObserver(ready)
	defer i.ReadySignal.RemoveObserver(ready)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	go func() {
		span.AddEvent("Starting container")
		res <- dockerClient.ContainerStart(ctx, i.ContainerId, container.StartOptions{})
		span.AddEvent("Start container returned")
		connectStreamsToContainer(streamContext, i.ContainerId, i.FunctionName, loggerProvider)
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
			slog.DebugContext(ctx, "function launched correctly")
			return nil
		}
	}
}

// Register a function as ready, send a ready signal, and return the invoke channel
func RegisterFunction(ctx context.Context, name, instance string) (<-chan string, error) {
	ctx, span := tracer.Start(ctx, "Register Function")
	defer span.End()

	slog.InfoContext(ctx, fmt.Sprintf("Registering function %s (ID=%d)", name, instance))
	f, ok := functions[name]
	if !ok || f == nil {
		span.SetStatus(codes.Error, "Invalid function")
		slog.ErrorContext(ctx, "Invalid function")
		return nil, errors.New("Function not found")
	}

	i, ok := f.FunctionPool[instance]
	if !ok || i == nil {
		span.SetStatus(codes.Error, "Invalid function instance")
		slog.ErrorContext(ctx, "Invalid function instance")
		return nil, errors.New("Function instance not found")
	}
	i.IsReady = true
	i.ReadySignal.Notify(struct{}{})
	i.InvokeChannel = make(chan string)
	span.SetStatus(codes.Ok, "Function registered successfully")
	return i.InvokeChannel, nil
}

func DeRegisterFunction(ctx context.Context, name, instance string) {
	ctx, span := tracer.Start(ctx, "DeRegister Function")
	defer span.End()

	slog.InfoContext(ctx, fmt.Sprintf("DeRegistering function %s (ID=%s)", name, instance))
	f, ok := functions[name]
	if ok && f != nil {
		i, ok := f.FunctionPool[instance]
		if ok && i != nil {
			close(i.InvokeChannel)
			delete(f.FunctionPool, instance)
			span.SetStatus(codes.Ok, "Function deregistered")
		} else {
			span.SetStatus(codes.Error, "function instance not found")
			slog.ErrorContext(ctx, "function %s, instance %s not found", name, instance)
		}

		// TODO: remove the function record if the execution pull is empty
	} else {
		span.SetStatus(codes.Error, "function not found")
		slog.ErrorContext(ctx, "function %s not found", name)
	}
}

func InvokeFunction(ctx context.Context, manifest *types.FunctionManifest, invocation *invocationsmanager.Invoke) (int32, error) {
	ctx, span := tracer.Start(ctx, "invoke function")
	defer span.End()

	span.SetAttributes(
		attribute.String("function_name", manifest.FunctionName),
		attribute.String("function_image", manifest.ImageName),
	)

	// Lock the memory access so that the maps of running function is consistent on all goroutines
	startLock.Lock()
	f, ok := functions[manifest.FunctionName]
	if !ok || f == nil {
		f = instantiateFunction(manifest)
	}
	startLock.Unlock()

	var instance *FunctionInstance
	for _, i := range f.FunctionPool {
		if i.TryLock() {
			instance = i
			break
		}
	}

	if instance == nil {
		if i, err := f.CreateInstance(ctx); err != nil {
			slog.ErrorContext(ctx, err.Error())
			slog.ErrorContext(ctx, "Unable to create the container instance")
			return -1, err
		} else {
			instance = i
			instance.Lock()
		}
	}

	if !instance.IsReady {
		slog.InfoContext(ctx, "Launching function "+manifest.FunctionName)
		if err := instance.Execute(ctx, f.Context, f.LoggerProvider); err != nil {
			slog.ErrorContext(ctx, err.Error())
			slog.ErrorContext(ctx, "Unable to execute the container instance")
			delete(f.FunctionPool, instance.Id)
			return -1, err
		}
		go shutdownFunction(ctx, instance) // Launch or reset the shutdown routine
	} else {
		instance.ShutdownTimer.Reset(1 * time.Minute)
		slog.InfoContext(ctx, fmt.Sprintf("Resetting shutdown timer for function %s", f.Name))
	}

	event, _ := json.Marshal(&invocationsmanager.InvocationEvent{
		Id:      invocation.Id,
		Payload: invocation.Payload,
	})

	slog.InfoContext(ctx, fmt.Sprintf("Sending invoke event for function %s", f.Name))

	if instance.InvokeChannel == nil {
		slog.ErrorContext(ctx, "No listener for function "+f.Name)
		return -1, errors.New("no listener for function " + f.Name)
	}

	instance.InvokeChannel <- string(event)
	invocation.FunctionInstanceId = instance.Id

	slog.InfoContext(ctx, fmt.Sprintf("Sent invoke event for function %s", f.Name))

	return f.Timeout, nil
}

func shutdownFunction(ctx context.Context, instance *FunctionInstance) {
	ctx, span := tracer.Start(ctx, "shutdown function")
	defer span.End()

	if instance.ShutdownTimer != nil {
		span.AddEvent("reset timer")
		slog.InfoContext(ctx, fmt.Sprintf("Resetting shutdown timer for function %s", instance.FunctionName))
		instance.ShutdownTimer.Reset(1 * time.Minute)
		return
	}

	slog.InfoContext(ctx, fmt.Sprintf("Starting shutdown timer for function %s", instance.FunctionName))
	instance.ShutdownTimer = time.NewTimer(1 * time.Minute)

	// Wait for the timer to tick
	<-instance.ShutdownTimer.C
	slog.InfoContext(ctx, fmt.Sprintf("Shutdown timer for function %s has ticked, stopping the container", instance.FunctionName))
	instance.IsReady = false
	dockerClient.ContainerStop(context.Background(), instance.ContainerId, container.StopOptions{})
	delete(functions, instance.FunctionName)

	function, ok := functions[instance.FunctionName]

	startLock.Lock()
	if ok && function != nil && len(function.FunctionPool) == 0 {
		span.AddEvent("removed function from global map")
		function.LoggerProvider.Shutdown(ctx)
		delete(functions, instance.FunctionName)
	}
	startLock.Unlock()

	span.SetStatus(codes.Ok, "container stopped")
}

func ToList() iter.Seq[*Function] {
	return maps.Values(functions)
}

func ReleaseInvocation(ctx context.Context, functionName, instanceId string) error {
	_, span := tracer.Start(ctx, "release function")
	defer span.End()

	span.SetAttributes(
		attribute.String("function_name", functionName),
		attribute.String("instance_id", instanceId),
	)

	f, ok := functions[functionName]
	if ok && f != nil {
		i, ok := f.FunctionPool[instanceId]
		if ok && i != nil {
			i.Unlock()
			span.SetStatus(codes.Ok, "function unlocked")
			return nil
		} else {
			span.SetStatus(codes.Error, "instance does not exists")
		}
	} else {
		span.SetStatus(codes.Error, "function does not exists")
	}
	return errors.New("function or invocation does not exists")
}

func CountRunningInstances() int {
	instances := 0
	for _, f := range functions {
		instances = instances + len(f.FunctionPool)
	}
	return instances
}

func GetFunctionsSummary() map[string]runnerfunctionsummary.InstanceSummary {
	ret := make(map[string]runnerfunctionsummary.InstanceSummary)

	for functionName, function := range functions {
		ret[functionName] = runnerfunctionsummary.InstanceSummary{
			InstancesCount: len(function.FunctionPool),
			ImageName:      function.ImageName,
			ImageHash:      "",
			MemoryBytes:    128 * 1024 * 1024, // TODO: memory allocation should be dynamic
			Timeout:        int(function.Timeout),
		}
	}

	return ret
}

func connectStreamsToContainer(ctx context.Context, containerId, functionName string, loggerProvider *sdklog.LoggerProvider) {
	ctx, span := tracer.Start(ctx, "log ingestion")
	defer span.End()

	span.SetAttributes(
		attribute.String("containerId", containerId),
		attribute.String("functionName", functionName),
	)

	logStream, err := dockerClient.ContainerLogs(ctx, containerId, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Since:      time.Now().Format(time.RFC3339),
		Timestamps: false,
		Follow:     true,
	})

	if err != nil {
		slog.ErrorContext(ctx, "Unable to read logs from container %s", containerId)
		span.SetStatus(codes.Error, "unable to read logs from container")
		return
	}
	defer logStream.Close()

	var wg sync.WaitGroup
	wg.Add(3)

	otelLogger := loggerProvider.Logger(fmt.Sprintf("%s-%s", functionName, containerId))

	stdoutReader, stdoutWriter := io.Pipe()
	stderrReader, stderrWriter := io.Pipe()

	go func() {
		defer wg.Done()
		defer stdoutWriter.Close()
		defer stderrWriter.Close()

		_, err := stdcopy.StdCopy(stdoutWriter, stderrWriter, logStream)
		if err != nil {
			slog.ErrorContext(ctx, "unable to pipe stream from container %s", containerId)
			span.SetStatus(codes.Error, "unable to pipe stream from container")
		}
	}()

	processStreams := func(reader io.Reader, severity log.Severity) {
		defer wg.Done()

		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			line := scanner.Text()

			logRecord := log.Record{}
			logRecord.SetTimestamp(time.Now())
			logRecord.SetBody(log.StringValue(line))
			logRecord.SetSeverity(severity)

			otelLogger.Emit(ctx, logRecord)
		}
	}

	go processStreams(stdoutReader, log.SeverityInfo)
	go processStreams(stderrReader, log.SeverityError)

	wg.Wait()
	slog.InfoContext(ctx, "log stream finished")
	span.SetStatus(codes.Ok, "log stream finished")
}

func GetImages() map[string]string {
	images, err := dockerClient.ImageList(context.Background(), image.ListOptions{})

	if err != nil {
		slog.Error(err.Error())
	}

	imageMap := make(map[string]string)

	for _, image := range images {
		hash := image.ID

		if len(image.RepoTags) > 0 {
			tag := image.RepoTags[0]
			imageMap[tag] = hash

			slog.Debug("%s %s", tag, hash)
		}
	}

	return imageMap
}
