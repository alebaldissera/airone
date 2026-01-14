package surrealdb

import (
	"context"
	"log/slog"

	"github.com/surrealdb/surrealdb.go"
	"github.com/surrealdb/surrealdb.go/pkg/models"
	"go.opentelemetry.io/otel/codes"
)

func (db *SurrealDBClient) DeleteFunction(ctx context.Context, functionName string) error {
	ctx, span := tracer.Start(ctx, "surrealdb create function")
	defer span.End()

	recordId := models.NewRecordID("functions", functionName)
	_, err := surrealdb.Delete[SurrealDBFunctionManifest](ctx, db.DB, recordId)

	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to create function")
		return err
	}

	span.SetStatus(codes.Ok, "ok")
	return nil
}
