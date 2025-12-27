package surrealdb

import (
	"context"
	"log/slog"

	controllerDb "github.com/alebaldissera/airone/controller/db"
	"github.com/surrealdb/surrealdb.go"
	"go.opentelemetry.io/otel/codes"
)

func (db *SurrealDBClient) RemoveRunner(ctx context.Context, runnerId string) error {
	ctx, span := tracer.Start(ctx, "surrealdb remove runner")
	defer span.End()

	id, err := UnmarshalId(runnerId)
	if err != nil {
		span.SetStatus(codes.Error, "invalid runner id")
		slog.ErrorContext(ctx, err.Error())
		return err
	}

	obj, err := surrealdb.Delete[SurrealDBRunnerManifest](ctx, db.DB, id)

	if err != nil {
		span.SetStatus(codes.Error, "unable to delete runner")
		slog.ErrorContext(ctx, err.Error())
		return err
	}

	if obj == nil {
		span.SetStatus(codes.Ok, "no runner removed")
		slog.InfoContext(ctx, "no matching runner")

		return controllerDb.NoRecordDeleted
	}

	span.SetStatus(codes.Ok, "runner successfully deleted")
	return nil
}
