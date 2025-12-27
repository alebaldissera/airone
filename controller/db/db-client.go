package db

import (
	"context"
	"errors"

	runnermanifest "github.com/alebaldissera/airone/shared-types/runner-manifest"
)

// Adds to this interface all methods to perform actions on a database client
type DBClient interface {
	ListRunners(ctx context.Context) ([]*runnermanifest.RunnerManifest, error)
	AddRunner(ctx context.Context, runner *runnermanifest.RunnerManifestBase) (*runnermanifest.RunnerManifest, error)
	RemoveRunner(ctx context.Context, runnerId string) error
}

var Database DBClient

var RecordAlreadyExistsError = errors.New("record already exists")
var NoRecordDeleted = errors.New("no record deleted")
