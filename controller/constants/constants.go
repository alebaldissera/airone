package constants

import "github.com/alebaldissera/airone/controller/types"

const (
	OTEL_SERVICE_NAMESPACE = "Airone"
	OTEL_SERVICE_NAME      = "Controller"
	OTEL_NAME              = "github.com/alebaldissera/airone/controller"
	FUNCTION_SRC_BASE_PATH = "functions_src"
	BUILD_TASK_BASE_PATH   = "build"

	FUNCTION_TASK_STATE_INITIALIZED types.CreateFunctionTaskStatus = "INITIALIZED"
	FUNCTION_TASK_STATE_PREPARING   types.CreateFunctionTaskStatus = "PREPARING"
	FUNCTION_TASK_STATE_BUILDING    types.CreateFunctionTaskStatus = "BUILDING"
	FUNCTION_TASK_STATE_PUSHING     types.CreateFunctionTaskStatus = "PUSHING"
	FUNCTION_TASK_STATE_CLEANUP     types.CreateFunctionTaskStatus = "CLEANUP"
	FUNCTION_TASK_STATE_COMPLETED   types.CreateFunctionTaskStatus = "COMPLETED"
	FUNCTION_TASK_STATE_FAILED      types.CreateFunctionTaskStatus = "FAILED"
)
