package db

import (
	"context"
	"errors"

	"github.com/alebaldissera/airone/controller/types"
	functionmanifest "github.com/alebaldissera/airone/shared-types/function-manifest"
)

// Adds to this interface all methods to perform actions on a database client
type DBClient interface {
	GetFunction(ctx context.Context, name string) (*functionmanifest.FunctionManifest, error)
	CreateFunction(ctx context.Context, taskDescriptor types.BaseCreateFunctionTask, imageName, imageHash string) (*functionmanifest.FunctionManifest, error)
	DeleteFunction(ctx context.Context, functionName string) error

	CreateFunctionCreateTask(ctx context.Context, taskDescriptor types.BaseCreateFunctionTask) (*types.CreateFunctionTask, error)
	UpdateFunctionCreateTaskStatus(ctx context.Context, taskId, status string) (*types.CreateFunctionTask, error)
}

var Database DBClient

var RecordAlreadyExistsError = errors.New("record already exists")
var NoRecordDeleted = errors.New("no record deleted")
var NoRecordFound = errors.New("no record found")
