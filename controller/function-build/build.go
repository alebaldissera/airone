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
	"github.com/alebaldissera/airone/controller/db"
	"github.com/alebaldissera/airone/controller/types"
	"github.com/alebaldissera/airone/controller/utils"
	"github.com/docker/docker/api/types/build"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

var docker *client.Client

const BUILD_TASK_BASE_PATH = "build"

var tracer = otel.GetTracerProvider().Tracer("com.github.com/airone/controller/function-build")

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

func BuildFunction(buildTask types.CreateFunctionTask) {
	ctx, span := tracer.Start(context.Background(), "building function")
	defer span.End()

	_, err := db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "PREPARING")
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to update task status")
		return
	}

	buildPath := path.Join(BUILD_TASK_BASE_PATH, buildTask.TaskId)
	os.MkdirAll(buildPath, 0755)

	// Unzip src file
	err = utils.Unzip(buildTask.ZipPath, buildPath)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to unzip the source")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	err = utils.CopyFile("runtimes/nodejs/Dockerfile", filepath.Join(buildPath, "Dockerfile"))
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to copy dockerfile")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	buildContext, err := createBuildContext(buildPath)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to create build context")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "BUILDING")

	imageTag := fmt.Sprintf("%s/functions/%s:%d", config.Config().Registry, buildTask.FunctionName, buildTask.FunctionVersion)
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
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to build docker image")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}
	defer imageBuildResponse.Body.Close()
	_, err = io.Copy(os.Stdout, imageBuildResponse.Body)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to complete image building")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "PUSHING")

	pushResponse, err := docker.ImagePush(ctx, imageTag, image.PushOptions{})
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to push image to repository")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}
	defer pushResponse.Close()

	_, err = io.Copy(os.Stdout, pushResponse)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to complete upload image to registry")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	db.Database.CreateFunction(ctx, buildTask.BaseCreateFunctionTask, imageTag, "")
	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "CLEANUP")

	// TODO: Refine the cleanup process, remove the local image and any other file remaining in the filesystem.
	os.Remove(buildTask.ZipPath)
	os.Remove(buildTask.TaskId)
	os.RemoveAll(buildPath)

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "COMPLETED")
}

func UpdateFunction(buildTask types.CreateFunctionTask) {
	ctx, span := tracer.Start(context.Background(), "updating function")
	defer span.End()

	_, err := db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "PREPARING")
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to update task status")
		return
	}

	buildPath := path.Join(BUILD_TASK_BASE_PATH, buildTask.TaskId)
	os.MkdirAll(buildPath, 0755)

	// Unzip src file
	err = utils.Unzip(buildTask.ZipPath, buildPath)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to unzip the source")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	err = utils.CopyFile("runtimes/nodejs/Dockerfile", filepath.Join(buildPath, "Dockerfile"))
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to copy dockerfile")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	buildContext, err := createBuildContext(buildPath)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to create build context")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "BUILDING")

	imageTag := fmt.Sprintf("%s/functions/%s:%d", config.Config().Registry, buildTask.FunctionName, buildTask.FunctionVersion)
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
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to build docker image")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}
	defer imageBuildResponse.Body.Close()
	_, err = io.Copy(os.Stdout, imageBuildResponse.Body)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to complete image building")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	// inspect, err := docker.ImageInspect(ctx, imageTag)
	// if err != nil {
	// 	slog.ErrorContext(ctx, err.Error())
	// 	span.SetStatus(codes.Error, "unable to inspect image")
	// 	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
	// 	return
	// }

	// imageHash := inspect.Descriptor.Digest.String()

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "PUSHING")

	pushResponse, err := docker.ImagePush(ctx, imageTag, image.PushOptions{})
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to push image to repository")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}
	defer pushResponse.Close()

	_, err = io.Copy(os.Stdout, pushResponse)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to complete upload image to registry")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	_, err = db.Database.UpdateFunction(ctx, buildTask, imageTag)

	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to push image to repository")
		db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "FAILED")
		return
	}

	// TODO: update the db record to point to the latest image version and hash
	// db.Database.CreateFunction(ctx, buildTask.BaseCreateFunctionTask, imageTag, imageHash)
	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "CLEANUP")

	// TODO: Refine the cleanup process, remove the local image and any other file remaining in the filesystem.
	os.Remove(buildTask.ZipPath)
	os.Remove(buildTask.TaskId)
	os.RemoveAll(buildPath)

	db.Database.UpdateFunctionCreateTaskStatus(ctx, buildTask.TaskId, "COMPLETED")
}
