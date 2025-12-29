package types

import runnermanifest "github.com/alebaldissera/airone/shared-types/runner-manifest"

type Worker struct {
	Manifest        runnermanifest.RunnerManifest
	UsageStatistics struct {
		CPU              float64
		RAM              float64
		RunningInstances int
	}
}
