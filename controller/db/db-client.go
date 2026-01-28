package db

import (
	"context"
	"errors"

	"github.com/alebaldissera/airone/controller/types"
	functionmanifest "github.com/alebaldissera/airone/shared-types/function-manifest"
)

// Adds to this interface all methods to perform actions on a database client.
type DBClient interface {
	// Get a function by name.
	GetFunction(ctx context.Context, name string) (*functionmanifest.FunctionManifest, error)
	// Create a function given the creation task and image data.
	CreateFunction(ctx context.Context, taskDescriptor types.BaseCreateFunctionTask, imageName, imageHash string) (*functionmanifest.FunctionManifest, error)
	// Delete a function.
	DeleteFunction(ctx context.Context, functionName string) error
	// Update a function
	UpdateFunction(ctx context.Context, taskDescriptor types.CreateFunctionTask, imageName string) (*functionmanifest.FunctionManifest, error)

	// Create a function creation task.
	// A creation process is completely asynchronous and is tracked by a creation task
	CreateFunctionCreateTask(ctx context.Context, taskDescriptor types.BaseCreateFunctionTask) (*types.CreateFunctionTask, error)
	// Update the status of a function creation task.
	UpdateFunctionCreateTaskStatus(ctx context.Context, taskId string, status types.CreateFunctionTaskStatus) (*types.CreateFunctionTask, error)
}

var Database DBClient

// Default error when trying to insert a record that already exists.
var RecordAlreadyExistsError = errors.New("record already exists")

// Default error when trying to delete a record but the action was not performed.
var NoRecordDeleted = errors.New("no record deleted")

// Default error when no record was found.
var NoRecordFound = errors.New("no record found")
