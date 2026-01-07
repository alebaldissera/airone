package db

import (
	"context"
	"errors"

	functionmanifest "github.com/alebaldissera/airone/shared-types/function-manifest"
)

// Adds to this interface all methods to perform actions on a database client
type DBClient interface {
	GetFunction(ctx context.Context, name string) (*functionmanifest.FunctionManifest, error)
}

var Database DBClient

var RecordAlreadyExistsError = errors.New("record already exists")
var NoRecordDeleted = errors.New("no record deleted")
var NoRecordFound = errors.New("no record found")
