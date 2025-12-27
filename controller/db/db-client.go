package db

import (
	"context"
	"errors"

	"github.com/alebaldissera/airone/controller/types"
)

// Adds to this interface all methods to perform actions on a database client
type DBClient interface {
	ListRunners(ctx context.Context) ([]*types.RunnerManifest, error)
	AddRunner(ctx context.Context, runner *types.RunnerManifestBase) (*types.RunnerManifest, error)
	RemoveRunner(ctx context.Context, runnerId string) error
}

var Database DBClient

var RecordAlreadyExistsError = errors.New("record already exists")
var NoRecordDeleted = errors.New("no record deleted")
