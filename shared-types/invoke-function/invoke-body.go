package invokefunction

type InvokeBody struct {
	Payload         string `json:"payload"`
	FunctionName    string `json:"function"`
	ContainerImage  string `json:"image"`
	FunctionTimeout int32  `json:"timeout"`
}
