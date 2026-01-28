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

func (db *SurrealDBClient) UpdateFunction(
	ctx context.Context,
	taskDescriptor types.CreateFunctionTask,
	imageName string,
) (*functionmanifest.FunctionManifest, error) {
	ctx, span := tracer.Start(ctx, "update function database")
	defer span.End()

	recordId := models.NewRecordID("functions", taskDescriptor.FunctionName)
	updatedFunction, err := surrealdb.Update[SurrealDBFunctionManifest](ctx, db.DB, recordId, functionmanifest.FunctionManifestBase{
		Name:      taskDescriptor.FunctionName,
		Image:     imageName,
		ImageHash: "",
		Timeout:   taskDescriptor.Timeout,
		Memory:    taskDescriptor.Memory,
		Version:   taskDescriptor.FunctionVersion,
	})
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
		slog.ErrorContext(ctx, err.Error())
		return nil, err
	}

	return updatedFunction.ToGenericManifest(), nil
}
