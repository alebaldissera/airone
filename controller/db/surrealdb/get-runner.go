package surrealdb

import (
	"context"
	"errors"

	runnermanifest "github.com/alebaldissera/airone/shared-types/runner-manifest"
)

func (db *SurrealDBClient) GetRunnerByHostAndPort(ctx context.Context, host string, port int32) (*runnermanifest.RunnerManifest, error) {
	return nil, errors.New("Not implemented")
}
