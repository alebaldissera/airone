package surrealdb

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/alebaldissera/airone/controller/constants"
	"github.com/alebaldissera/airone/controller/db"
	"github.com/alebaldissera/airone/controller/types"
	"github.com/alebaldissera/airone/controller/utils"
	"github.com/surrealdb/surrealdb.go"
	"github.com/surrealdb/surrealdb.go/pkg/models"
	"go.opentelemetry.io/otel/attribute"
)

func (surreal *SurrealDBClient) CreateFunctionCreateTask(ctx context.Context, taskDescriptor types.BaseCreateFunctionTask) (*types.CreateFunctionTask, error) {
	ctx, span := tracer.Start(ctx, "create function create task")
	defer span.End()

	span.SetAttributes(attribute.String("function name", taskDescriptor.FunctionName))

	slog.DebugContext(ctx, string(utils.IgnoreError(json.Marshal(taskDescriptor))))

	// Checks if there is an on-the-fly task for the specified function name
	// COMPLETED and FAILED states are the two possibile final states
	query := fmt.Sprintf(
		"SELECT * FROM create_function_task WHERE name = $functionName AND taskStatus NOT IN [\"%s\", \"%s\"]",
		constants.FUNCTION_TASK_STATE_COMPLETED,
		constants.FUNCTION_TASK_STATE_FAILED,
	)

	record, err := surrealdb.Query[[]SurrealDBCreateFunctionTask](
		ctx,
		surreal.DB,
		query,
		map[string]any{
			"functionName": taskDescriptor.FunctionName,
		})

	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		return nil, err
	}

	if len((*record)[0].Result) != 0 {
		return nil, db.RecordAlreadyExistsError
	}
	span.AddEvent("no-function-found")

	recordId := models.NewRecordID("create_function_task", taskDescriptor.TaskId)
	res, err := surrealdb.Create[SurrealDBCreateFunctionTask](ctx, surreal.DB, recordId, taskDescriptor)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		return nil, err
	}

	span.AddEvent("task-created")
	return res.ToGenericTask(), nil
}

func (surreal *SurrealDBClient) UpdateFunctionCreateTaskStatus(ctx context.Context, taskId string, status types.CreateFunctionTaskStatus) (*types.CreateFunctionTask, error) {
	ctx, span := tracer.Start(ctx, "update function create task status")
	defer span.End()

	span.SetAttributes(
		attribute.String("taskId", taskId),
		attribute.String("status", string(status)),
	)

	// recordID := models.NewRecordID("create_function_task", taskId)
	res, err := surrealdb.Query[[]SurrealDBCreateFunctionTask](ctx, surreal.DB, "UPDATE $id SET taskStatus = $newStatus", map[string]any{
		"newStatus": status,
		"id":        models.NewRecordID("create_function_task", taskId),
	})

	if err != nil {
		return nil, err
	}

	return (*res)[0].Result[0].ToGenericTask(), nil
}
