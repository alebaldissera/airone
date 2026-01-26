// This package contains the type definition of the function manifest
package functionmanifest

// Function manifest structure. Contains metadata about a function and is stored into the persistency layer
type FunctionManifestBase struct {
	// Name of the function
	Name string `json:"name"`
	// Name of the current image in the shared registry
	Image string `json:"image"`
	// Image hash of the current image in the shared registry
	ImageHash string `json:"imageHash"`
	// Function timeout
	Timeout int `json:"timeout"`
	// Function memory allocation in MiB
	Memory int `json:"memory"`
	// Function current version number
	Version int `json:"version"`
}

// Function manifest structure with ID serialized as string
type FunctionManifest struct {
	FunctionManifestBase
	// ID of the database record
	ID string `json:"id,omitempty"`
}
