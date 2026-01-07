package surrealdb

import (
	"context"
	"log/slog"

	dbclient "github.com/alebaldissera/airone/controller/db"
	functionmanifest "github.com/alebaldissera/airone/shared-types/function-manifest"
	"github.com/surrealdb/surrealdb.go"
	"go.opentelemetry.io/otel/codes"
)

func (db *SurrealDBClient) GetFunction(ctx context.Context, name string) (*functionmanifest.FunctionManifest, error) {
	ctx, span := tracer.Start(ctx, "surrealdb get function")
	defer span.End()
	result, err := surrealdb.Query[[]SurrealDBFunctionManifest](ctx, db.DB, "SELECT * FROM functions WHERE name = $functionName", map[string]any{
		"functionName": name,
	})

	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to fetch functions")
		return nil, err
	}

	if len(*result) == 0 || len((*result)[0].Result) == 0 {
		span.SetStatus(codes.Error, "no function found")
		return nil, dbclient.NoRecordFound
	}

	span.SetStatus(codes.Ok, "ok")
	return (*result)[0].Result[0].ToGenericManifest(), nil
}
