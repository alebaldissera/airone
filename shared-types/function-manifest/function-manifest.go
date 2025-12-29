package functionmanifest

type FunctionManifestBase struct {
	Name    string `json:"name"`
	Image   string `json:"image"`
	Timeout int    `json:"timeout"`
}

type FunctionManifest struct {
	FunctionManifestBase
	ID string `json:"id,omitempty"`
}
