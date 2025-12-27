package surrealdb

import (
	"github.com/alebaldissera/airone/controller/utils"
	runnermanifest "github.com/alebaldissera/airone/shared-types/runner-manifest"
	"github.com/surrealdb/surrealdb.go"
	"github.com/surrealdb/surrealdb.go/pkg/models"
)

type SurrealDBClient struct {
	DB *surrealdb.DB
}

type SurrealDBRunnerManifest struct {
	runnermanifest.RunnerManifestBase
	ID *models.RecordID `json:"id,omitempty"`
}

func (manifest *SurrealDBRunnerManifest) ToGenericManifest() *runnermanifest.RunnerManifest {
	return &runnermanifest.RunnerManifest{
		ID: string(utils.IgnoreError(manifest.ID.MarshalCBOR())),
		RunnerManifestBase: runnermanifest.RunnerManifestBase{
			Host: manifest.Host,
			Port: manifest.Port,
		},
	}
}
