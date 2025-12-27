package surrealdb

import (
	"context"
	"log/slog"

	"github.com/alebaldissera/airone/controller/utils"
	runnermanifest "github.com/alebaldissera/airone/shared-types/runner-manifest"
	"github.com/surrealdb/surrealdb.go"
	"go.opentelemetry.io/otel/codes"
)

func (db *SurrealDBClient) ListRunners(ctx context.Context) ([]*runnermanifest.RunnerManifest, error) {
	ctx, span := tracer.Start(ctx, "surrealdb list runners")
	defer span.End()

	res, err := surrealdb.Select[[]SurrealDBRunnerManifest](ctx, db.DB, "runners")
	if err != nil {
		span.SetStatus(codes.Error, "unable to list runners")
		slog.ErrorContext(ctx, err.Error())
		return nil, err
	}

	return utils.Map(*res, func(e SurrealDBRunnerManifest) *runnermanifest.RunnerManifest {
		return e.ToGenericManifest()
	}), nil
}
