package surrealdb

import (
	"github.com/alebaldissera/airone/controller/types"
	"github.com/alebaldissera/airone/controller/utils"
	functionmanifest "github.com/alebaldissera/airone/shared-types/function-manifest"
	"github.com/surrealdb/surrealdb.go"
	"github.com/surrealdb/surrealdb.go/pkg/models"
)

type SurrealDBClient struct {
	DB *surrealdb.DB
}

type SurrealDBFunctionManifest struct {
	functionmanifest.FunctionManifestBase
	ID *models.RecordID `json:"id,omitempty"`
}

func (manifest *SurrealDBFunctionManifest) ToGenericManifest() *functionmanifest.FunctionManifest {
	return &functionmanifest.FunctionManifest{
		ID: string(utils.IgnoreError(manifest.ID.MarshalCBOR())),
		FunctionManifestBase: functionmanifest.FunctionManifestBase{
			Name:    manifest.Name,
			Image:   manifest.Image,
			Timeout: manifest.Timeout,
		},
	}
}

type SurrealDBCreateFunctionTask struct {
	types.BaseCreateFunctionTask
	ID *models.RecordID `json:"id,omitempty"`
}

func (task *SurrealDBCreateFunctionTask) ToGenericTask() *types.CreateFunctionTask {
	return &types.CreateFunctionTask{
		ID: string(utils.IgnoreError(task.ID.MarshalCBOR())),
		BaseCreateFunctionTask: types.BaseCreateFunctionTask{
			FunctionName: task.FunctionName,
			TaskId:       task.TaskId,
			Memory:       task.Memory,
			Timeout:      task.Timeout,
			Runtime:      task.Runtime,
			ZipPath:      task.ZipPath,
			TaskStatus:   task.TaskStatus,
		},
	}
}
