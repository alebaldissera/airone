package functionbuild

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path"
	"path/filepath"

	"github.com/alebaldissera/airone/controller/config"
	"github.com/alebaldissera/airone/controller/constants"
	"github.com/alebaldissera/airone/controller/db"
	"github.com/alebaldissera/airone/controller/types"
	"github.com/alebaldissera/airone/controller/utils"
	"github.com/docker/docker/api/types/build"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

var docker *client.Client

var tracer = otel.GetTracerProvider().Tracer(constants.OTEL_NAME + "function-build")

func Init() {
	d, err := client.NewClientWithOpts(client.FromEnv)
	if err != nil {
		log.Fatalln("Unable to connect to docker", err.Error())
	}

	docker = d
}

func createBuildContext(dir string) (io.Reader, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	defer tw.Close()

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if !info.Mode().IsRegular() {
			return nil
		}

		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		header, err := tar.FileInfoHeader(info, info.Name())
		if err != nil {
			return err
		}

		header.Name = relPath
		if err := tw.WriteHeader(header); err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}

		defer file.Close()
		_, err = io.Copy(tw, file)
		return err
	})

	if err != nil {
		return nil, err
	}
	return &buf, nil
}

func taskFailedHandle(ctx context.Context, span trace.Span, err error, taskId, message string) {
	slog.ErrorContext(ctx, err.Error())
	span.SetStatus(codes.Error, message)
	db.Database.UpdateFunctionCreateTaskStatus(ctx, taskId, constants.FUNCTION_TASK_STATE_FAILED)
}

func prepareFiles(ctx context.Context, span trace.Span, task types.CreateFunctionTask) (string, io.Reader, error) {
	buildPath := path.Join(constants.BUILD_TASK_BASE_PATH, task.TaskId)
	os.MkdirAll(buildPath, 0755)

	// Unzip src file
	err := utils.Unzip(task.ZipPath, buildPath)
	if err != nil {
		taskFailedHandle(ctx, span, err, task.TaskId, "unable to unzip the source")
		return "", nil, err
	}

	err = utils.CopyFile("runtimes/nodejs/Dockerfile", filepath.Join(buildPath, "Dockerfile"))
	if err != nil {
		taskFailedHandle(ctx, span, err, task.TaskId, "unable to copy dockerfile")
		return "", nil, err
	}

	buildContext, err := createBuildContext(buildPath)
	if err != nil {
		taskFailedHandle(ctx, span, err, task.TaskId, "unable to create build context")
		return "", nil, err
	}

	return buildPath, buildContext, nil
}

func buildDockerImage(ctx context.Context, span trace.Span, task types.CreateFunctionTask, buildContext io.Reader) (string, error) {
	imageTag := fmt.Sprintf("%s/functions/%s:%d", config.Config().Registry, task.FunctionName, task.FunctionVersion)
	dockerRegistry := config.Config().Registry

	buildOptions := build.ImageBuildOptions{
		Tags:       []string{imageTag},
		Remove:     true,
		Dockerfile: "Dockerfile",
		BuildArgs: map[string]*string{
			"DOCKER_REGISTRY": &dockerRegistry,
		},
	}

	imageBuildResponse, err := docker.ImageBuild(ctx, buildContext, buildOptions)
	if err != nil {
		taskFailedHandle(ctx, span, err, task.TaskId, "unable to build docker image")
		return "", err
	}
	defer imageBuildResponse.Body.Close()
	_, err = io.Copy(io.Discard, imageBuildResponse.Body)
	if err != nil {
		taskFailedHandle(ctx, span, err, task.TaskId, "unable to complete image building")
		return "", err
	}

	return imageTag, nil
}

func pushDockerImage(ctx context.Context, span trace.Span, task types.CreateFunctionTask, imageTag string) error {
	pushResponse, err := docker.ImagePush(ctx, imageTag, image.PushOptions{})
	if err != nil {
		taskFailedHandle(ctx, span, err, task.TaskId, "unable to push image to repository")
		return err
	}
	defer pushResponse.Close()

	_, err = io.Copy(io.Discard, pushResponse)
	if err != nil {
		taskFailedHandle(ctx, span, err, task.TaskId, "unable to complete upload image to registry")
		return err
	}

	return nil
}

func cleanup(ctx context.Context, span trace.Span, task types.CreateFunctionTask, buildPath string) {
	// TODO: Refine the cleanup process, remove the local image and any other file remaining in the filesystem.
	os.Remove(task.ZipPath)
	os.Remove(task.TaskId)
	os.RemoveAll(buildPath)
}

func BuildFunction(buildTask types.CreateFunctionTask) {
	ctx, span := tracer.Start(context.Background(), "building function")
	defer span.End()

	_, err := db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_PREPARING)
	if err != nil {
		taskFailedHandle(ctx, span, err, buildTask.TaskId, "unable to update task status")
		return
	}

	buildPath, buildContext, err := prepareFiles(ctx, span, buildTask)
	if err != nil {
		return
	}

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_BUILDING)

	imageTag, err := buildDockerImage(ctx, span, buildTask, buildContext)
	if err != nil {
		return
	}

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_PUSHING)

	err = pushDockerImage(ctx, span, buildTask, imageTag)
	if err != nil {
		return
	}

	_, err = db.Database.CreateFunction(ctx, buildTask.BaseCreateFunctionTask, imageTag, "")
	if err != nil {
		taskFailedHandle(ctx, span, err, buildTask.TaskId, "unable to insert record into database")
		return
	}

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_CLEANUP)

	cleanup(ctx, span, buildTask, buildPath)

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_COMPLETED)
}

func UpdateFunction(buildTask types.CreateFunctionTask) {
	ctx, span := tracer.Start(context.Background(), "updating function")
	defer span.End()

	_, err := db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_PREPARING)
	if err != nil {
		taskFailedHandle(ctx, span, err, buildTask.TaskId, "unable to update task status")
		return
	}

	buildPath, buildContext, err := prepareFiles(ctx, span, buildTask)
	if err != nil {
		return
	}

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_BUILDING)

	imageTag, err := buildDockerImage(ctx, span, buildTask, buildContext)
	if err != nil {
		return
	}

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_PUSHING)

	err = pushDockerImage(ctx, span, buildTask, imageTag)
	if err != nil {
		return
	}

	_, err = db.Database.UpdateFunction(ctx, buildTask, imageTag)

	if err != nil {
		taskFailedHandle(ctx, span, err, buildTask.TaskId, "unable to push image to repository")
		return
	}

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_CLEANUP)

	cleanup(ctx, span, buildTask, buildPath)

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, constants.FUNCTION_TASK_STATE_COMPLETED)
}
