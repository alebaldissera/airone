package constants

const (
	OTEL_SERVICE_NAMESPACE = "Airone"
	OTEL_SERVICE_NAME      = "Runner"

	OTEL_SERVICE_FUNCTION_MANAGER = "function-manager"
	OTEL_SERVICE_FUNCTION_REFRESH = "function-refresh"

	OTEL_FUNCTION_SERVICE_NAMESPACE = "Functions"

	DOCKER_LABEL_FUNCTION         = "com.github.alebaldissera.airone.function"
	DOCKER_LABEL_FUNCTION_NAME    = "com.github.alebaldissera.airone.name"
	DOCKER_LABEL_FUNCTION_TIMEOUT = "com.github.alebaldissera.airone.timeout"
)
