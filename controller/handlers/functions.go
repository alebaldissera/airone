package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/alebaldissera/airone/controller/constants"
	"github.com/alebaldissera/airone/controller/db"
	functionbuild "github.com/alebaldissera/airone/controller/function-build"
	"github.com/alebaldissera/airone/controller/types"
	"github.com/alebaldissera/airone/controller/utils"
	"github.com/alebaldissera/airone/controller/workers"
	functiondto "github.com/alebaldissera/airone/shared-types/function-dto"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

var tracer = otel.GetTracerProvider().Tracer(constants.OTEL_NAME)

func InvokeFunction(res http.ResponseWriter, req *http.Request) {
	ctx, span := tracer.Start(req.Context(), "invoke function")
	defer span.End()

	name := req.PathValue("name")
	if name == "" {
		span.SetStatus(codes.Error, "invalid function name")
		res.WriteHeader(400)
		res.Write([]byte("invalid function name"))
		return
	}

	manifest, err := db.Database.GetFunction(ctx, name)
	if err != nil {
		span.SetStatus(codes.Error, "function not found")
		res.WriteHeader(404)
		res.Write([]byte("function not found"))
		return
	}

	payload := string(utils.IgnoreError(io.ReadAll(req.Body)))

	invocation := workers.CreateInvocation(ctx, manifest, payload)
	workers.SendInvocation(invocation)
	span.AddEvent("invocation sent")

	select {
	case result := <-invocation.ResponseChannel:
		res.WriteHeader(200)
		res.Write([]byte(result))
		span.SetStatus(codes.Ok, "function invoked")
	case err = <-invocation.ErrorChannel:
		res.WriteHeader(500)
		res.Write([]byte(err.Error()))
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "invocation failed")
	case <-ctx.Done():
		res.WriteHeader(500)
		res.Write([]byte("unknown error"))
		span.SetStatus(codes.Error, "unknown error")
	}
}

func CreateFunction(res http.ResponseWriter, req *http.Request) {
	ctx, span := tracer.Start(req.Context(), "create function")
	defer span.End()

	// Open request file
	file, header, err := req.FormFile("source")
	if err != nil {
		span.SetStatus(codes.Error, "Unable to read the file")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(400)
		res.Write([]byte("unable to get the source file"))
		return
	}
	defer file.Close()

	span.SetAttributes(attribute.Int("file_size", int(header.Size)))

	// Open destination file
	// This check may be refactored in the main of the controller to ensure the existence of this folder just once
	if _, err := os.Stat(constants.FUNCTION_SRC_BASE_PATH); os.IsNotExist(err) {
		os.Mkdir(constants.FUNCTION_SRC_BASE_PATH, 0755)
	}

	var createDto functiondto.CreateFunctionDto
	err = createDto.UnmarshallJSON([]byte(req.FormValue("metadata")))
	if err != nil {
		span.SetStatus(codes.Error, "unable to read request body")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(400)
		res.Write([]byte("unable to read request body"))
		return
	}

	_, err = db.Database.GetFunction(ctx, createDto.Name)
	// The function exists, I cannot proceed
	if err == nil {
		span.SetStatus(codes.Error, "another function with the same name already exists")
		slog.ErrorContext(ctx, "function already exists")
		res.WriteHeader(400)
		res.Write([]byte("another function with the same name already exists"))
		return
	} else if !errors.Is(err, db.NoRecordFound) { // Database error
		span.SetStatus(codes.Error, "database error")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("database error"))
		return
	}

	taskUuid := uuid.New().String()

	// create local file
	zipFilePath := filepath.Join(constants.FUNCTION_SRC_BASE_PATH, taskUuid+".zip")
	dst, err := os.Create(zipFilePath)
	if err != nil {
		span.SetStatus(codes.Error, "unable to create destination file")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("unable to create the destination file"))
		return
	}
	defer dst.Close()

	// Read file and deduct mime type
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		span.SetStatus(codes.Error, "unable to read source file")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("unable to to read source file"))
		return
	}

	if fileType := http.DetectContentType(fileBytes); fileType != "application/zip" {
		span.SetStatus(codes.Error, "invalid source file type")
		slog.ErrorContext(ctx, "incorrect file type "+fileType)
		res.WriteHeader(400)
		res.Write([]byte("invalid source file type"))
		return
	}

	// write file to disk
	if _, err := dst.Write(fileBytes); err != nil {
		span.SetStatus(codes.Error, "unable to write destination file")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("unable to to write destination file"))
		return
	}

	// create task in database
	task, err := db.Database.CreateFunctionCreateTask(ctx, types.BaseCreateFunctionTask{
		TaskId:          taskUuid,
		FunctionName:    createDto.Name,
		Memory:          createDto.Memory,
		Timeout:         createDto.Timeout,
		Runtime:         createDto.Runtime,
		ZipPath:         zipFilePath,
		TaskStatus:      "INITIALIZED",
		FunctionVersion: 0, // A create operation force the function version to 0
	})

	if err != nil && !errors.Is(err, db.RecordAlreadyExistsError) {
		span.SetStatus(codes.Error, "unable to create a new record")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("database error"))
		return
	} else if errors.Is(err, db.RecordAlreadyExistsError) {
		span.SetStatus(codes.Error, "function already exists")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(400)
		res.Write([]byte("function already exists"))
		return
	} else if err != nil {
		span.SetStatus(codes.Error, "unknown error while creating db record")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte(err.Error()))
	}

	// start build task
	go functionbuild.BuildFunction(*task)
	span.SetStatus(codes.Ok, "create task created")
	res.WriteHeader(202)
	res.Write(utils.IgnoreError(json.Marshal(task)))
}

func UpdateFunctionCode(res http.ResponseWriter, req *http.Request) {
	ctx, span := tracer.Start(req.Context(), "update function")
	defer span.End()

	// Open request file
	file, header, err := req.FormFile("source")
	if err != nil {
		span.SetStatus(codes.Error, "Unable to read the file")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(400)
		res.Write([]byte("unable to get the source file"))
		return
	}
	defer file.Close()

	span.SetAttributes(attribute.Int("file_size", int(header.Size)))

	// Open destination file
	// This check may be refactored in the main of the controller to ensure the existence of this folder just once
	if _, err := os.Stat(constants.FUNCTION_SRC_BASE_PATH); os.IsNotExist(err) {
		os.Mkdir(constants.FUNCTION_SRC_BASE_PATH, 0755)
	}

	functionName := req.PathValue("name")

	functionManifest, err := db.Database.GetFunction(ctx, functionName)
	// The function exists, I cannot proceed
	if errors.Is(err, db.NoRecordFound) { // Database error
		span.SetStatus(codes.Error, "function does not exist")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("function does not exist"))
		return
	} else if err != nil {
		span.SetStatus(codes.Error, "database error")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("database error"))
		return
	}

	taskUuid := uuid.New().String()

	// create local file
	zipFilePath := filepath.Join(constants.FUNCTION_SRC_BASE_PATH, taskUuid+".zip")
	dst, err := os.Create(zipFilePath)
	if err != nil {
		span.SetStatus(codes.Error, "unable to create destination file")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("unable to create the destination file"))
		return
	}
	defer dst.Close()

	// Read file and deduct mime type
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		span.SetStatus(codes.Error, "unable to read source file")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("unable to to read source file"))
		return
	}

	if http.DetectContentType(fileBytes) != "application/zip" {
		span.SetStatus(codes.Error, "invalid source file type")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(400)
		res.Write([]byte("invalid source file type"))
		return
	}

	// write file to disk
	if _, err := dst.Write(fileBytes); err != nil {
		span.SetStatus(codes.Error, "unable to write destination file")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("unable to to write destination file"))
		return
	}

	// create task in database
	task, err := db.Database.CreateFunctionCreateTask(ctx, types.BaseCreateFunctionTask{
		TaskId:          taskUuid,
		FunctionName:    functionManifest.Name,
		Memory:          128, // TODO: change this with the value from the manifest when it will be added
		Timeout:         functionManifest.Timeout,
		Runtime:         "node:jod-0.0.0", // functionManifest.Runtime, TODO: update this when value available
		ZipPath:         zipFilePath,
		TaskStatus:      "INITIALIZED",
		FunctionVersion: functionManifest.Version + 1,
	})

	if err != nil && !errors.Is(err, db.RecordAlreadyExistsError) {
		span.SetStatus(codes.Error, "unable to create a new record")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(500)
		res.Write([]byte("database error"))
		return
	} else if errors.Is(err, db.RecordAlreadyExistsError) {
		span.SetStatus(codes.Error, "function already exists")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(400)
		res.Write([]byte("function already exists"))
		return
	}

	// start build task
	go functionbuild.UpdateFunction(*task)
	span.SetStatus(codes.Ok, "create task created")
	res.WriteHeader(202)
	res.Write(utils.IgnoreError(json.Marshal(task)))
}

func DeleteFunction(res http.ResponseWriter, req *http.Request) {
	ctx, span := tracer.Start(req.Context(), "delete function")
	defer span.End()

	functionName := req.PathValue("name")
	if err := db.Database.DeleteFunction(ctx, functionName); err != nil {
		span.SetStatus(codes.Error, "unable to delete function")
		slog.ErrorContext(ctx, err.Error())
		res.WriteHeader(400)
		res.Write([]byte("unable to delete function"))
		return
	}

	span.SetStatus(codes.Ok, "function deleted")
	res.WriteHeader(http.StatusNoContent)
}
