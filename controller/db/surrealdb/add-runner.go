package surrealdb

import (
	"context"
	"log/slog"

	dbController "github.com/alebaldissera/airone/controller/db"
	runnermanifest "github.com/alebaldissera/airone/shared-types/runner-manifest"
	"github.com/surrealdb/surrealdb.go"
	"go.opentelemetry.io/otel/codes"
)

// Adds here all methods to interact with the database, the public interface should match DBClient

func (db *SurrealDBClient) AddRunner(ctx context.Context, runner *runnermanifest.RunnerManifestBase) (*runnermanifest.RunnerManifest, error) {

	ctx, span := tracer.Start(ctx, "add runner")
	defer span.End()

	mappedRunner := map[string]any{
		"host": runner.Host,
		"port": runner.Port,
	}

	res, err := surrealdb.Query[[]SurrealDBRunnerManifest](ctx, db.DB, "SELECT * FROM runners where host=$host and port=$port", mappedRunner)

	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to fetch runners")
		return nil, err
	}

	if len((*res)[0].Result) == 1 {
		span.SetStatus(codes.Error, "runner already present")
		return nil, dbController.RecordAlreadyExistsError
	}

	dbRunner, err := surrealdb.Create[SurrealDBRunnerManifest](ctx, db.DB, "runners", mappedRunner)

	if err != nil {
		span.SetStatus(codes.Error, "unable to create resource")
		slog.ErrorContext(ctx, err.Error())
		return nil, err
	}

	span.SetStatus(codes.Ok, "runner created")
	return dbRunner.ToGenericManifest(), nil
}
