package surrealdb

import (
	"context"
	"fmt"

	"github.com/alebaldissera/airone/controller/db"
	"github.com/alebaldissera/airone/controller/types"
	"github.com/surrealdb/surrealdb.go"
	"github.com/surrealdb/surrealdb.go/pkg/models"
	"go.opentelemetry.io/otel/attribute"
)

func (surreal *SurrealDBClient) CreateFunctionCreateTask(ctx context.Context, taskDescriptor types.BaseCreateFunctionTask) (*types.CreateFunctionTask, error) {
	ctx, span := tracer.Start(ctx, "create function create task")
	defer span.End()

	span.SetAttributes(attribute.String("function name", taskDescriptor.FunctionName))

	// Check if the function exists, otherwise the operation is an update
	record, err := surrealdb.Query[[]SurrealDBCreateFunctionTask](ctx, surreal.DB, "SELECT * FROM create_function_task WHERE name = @functionName", map[string]any{
		"functionName": taskDescriptor.FunctionName,
	})

	if err != nil {
		return nil, err
	}

	if len((*record)[0].Result) != 0 {
		return nil, db.RecordAlreadyExistsError
	}

	recordId := models.NewRecordID("create_function_task", taskDescriptor.TaskId)
	res, err := surrealdb.Create[SurrealDBCreateFunctionTask](ctx, surreal.DB, recordId, taskDescriptor)
	if err != nil {
		return nil, err
	}

	return res.ToGenericTask(), nil
}

func (surreal *SurrealDBClient) UpdateFunctionCreateTaskStatus(ctx context.Context, taskId, status string) (*types.CreateFunctionTask, error) {
	ctx, span := tracer.Start(ctx, "update function create task status")
	defer span.End()

	span.SetAttributes(
		attribute.String("taskId", taskId),
		attribute.String("status", status),
	)

	recordID := models.NewRecordID("create_function_task", taskId)
	updateQuery := fmt.Sprintf("UPDATE %s SET status = @newStatus", recordID.String())
	res, err := surrealdb.Query[[]SurrealDBCreateFunctionTask](ctx, surreal.DB, updateQuery, map[string]any{
		"newStatus": status,
	})

	if err != nil {
		return nil, err
	}

	return (*res)[0].Result[0].ToGenericTask(), nil
}
