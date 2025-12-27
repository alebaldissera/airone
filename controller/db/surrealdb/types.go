package surrealdb

import (
	"github.com/alebaldissera/airone/controller/types"
	"github.com/alebaldissera/airone/controller/utils"
	"github.com/surrealdb/surrealdb.go"
	"github.com/surrealdb/surrealdb.go/pkg/models"
)

type SurrealDBClient struct {
	DB *surrealdb.DB
}

type SurrealDBRunnerManifest struct {
	types.RunnerManifestBase
	ID *models.RecordID `json:"id,omitempty"`
}

func (manifest *SurrealDBRunnerManifest) ToGenericManifest() *types.RunnerManifest {
	return &types.RunnerManifest{
		ID: string(utils.IgnoreError(manifest.ID.MarshalCBOR())),
		RunnerManifestBase: types.RunnerManifestBase{
			Host: manifest.Host,
			Port: manifest.Port,
		},
	}
}
