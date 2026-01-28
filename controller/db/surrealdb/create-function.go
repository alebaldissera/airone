package surrealdb

import (
	"context"
	"log/slog"

	"github.com/alebaldissera/airone/controller/types"
	functionmanifest "github.com/alebaldissera/airone/shared-types/function-manifest"
	"github.com/surrealdb/surrealdb.go"
	"github.com/surrealdb/surrealdb.go/pkg/models"
	"go.opentelemetry.io/otel/codes"
)

func (db *SurrealDBClient) CreateFunction(ctx context.Context, taskDescriptor types.BaseCreateFunctionTask, imageName, imageHash string) (*functionmanifest.FunctionManifest, error) {
	ctx, span := tracer.Start(ctx, "surrealdb create function")
	defer span.End()

	manifest := functionmanifest.FunctionManifestBase{
		Name:      taskDescriptor.FunctionName,
		Image:     imageName,
		ImageHash: imageHash,
		Timeout:   taskDescriptor.Timeout,
		Version:   taskDescriptor.FunctionVersion,
		Memory:    taskDescriptor.Memory,
	}

	recordId := models.NewRecordID("functions", taskDescriptor.FunctionName)
	res, err := surrealdb.Create[SurrealDBFunctionManifest](ctx, db.DB, recordId, manifest)

	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to create function")
		return nil, err
	}

	span.SetStatus(codes.Ok, "ok")
	return res.ToGenericManifest(), nil
}
