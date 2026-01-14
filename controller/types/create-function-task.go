package types

type BaseCreateFunctionTask struct {
	TaskId       string `json:"taskId"`
	FunctionName string `json:"functionName"`
	Memory       int    `json:"memory"`
	Timeout      int    `json:"timeout"`
	Runtime      string `json:"runtime"`
	ZipPath      string `json:"zipPath"`
	Status       string `json:"status"`
}

type CreateFunctionTask struct {
	ID string `json:"id"`
	BaseCreateFunctionTask
}
