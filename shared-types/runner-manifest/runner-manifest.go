package runnermanifest

// RunnerManifest base fields
type RunnerManifestBase struct {
	Host string `json:"host"`
	Port int32  `json:"port"`
}

// RunnerManifest with ID
type RunnerManifest struct {
	RunnerManifestBase
	ID string `json:"id,omitempty"`
}
