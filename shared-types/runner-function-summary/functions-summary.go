package runnerfunctionsummary

type Summary struct {
	RunnerHostname string                     `json:"hostname"`
	TotalInstances int                        `json:"totalInstances"`
	Functions      map[string]InstanceSummary `json:"functions"`
	Cpu            float64                    `json:"cpu"`
	Memory         float64                    `json:"memory"`
	FunctionsCache map[string]string          `json:"functionCache"`
}

type InstanceSummary struct {
	InstancesCount int    `json:"instancesCount"`
	ImageName      string `json:"ImageName"`
	ImageHash      string `json:"imageHash"`
	MemoryBytes    int    `json:"memoryBytes"`
	Timeout        int    `json:"timeout"`
}
