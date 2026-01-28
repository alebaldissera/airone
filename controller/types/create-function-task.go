// This package contains types related to the controller
package types

type CreateFunctionTaskStatus string

// This struct describe a function creation task
// The creation process is asynchronous and this structure contains the metadata required to track the process
type BaseCreateFunctionTask struct {
	// Unique ID for the task
	TaskId string `json:"taskId"`
	// Function name related to the task
	FunctionName string `json:"functionName"`
	// Memory required by the function
	Memory int `json:"memory"`
	// Function's timeout
	Timeout int `json:"timeout"`
	// Function's runtime
	Runtime string `json:"runtime"`
	// Path to the user's uploaded code
	ZipPath string `json:"zipPath"`
	// Current task status
	TaskStatus CreateFunctionTaskStatus `json:"taskStatus"`
	// Function version, is the next function version, used by update tasks
	FunctionVersion int `json:"functionVersion"`
}

// This structure contains a string serialized ID of the database record
type CreateFunctionTask struct {
	ID string `json:"id"`
	BaseCreateFunctionTask
}
