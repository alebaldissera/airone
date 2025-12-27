package surrealdb

import "github.com/surrealdb/surrealdb.go/pkg/models"

func UnmarshalId(id string) (models.RecordID, error) {
	var res models.RecordID
	err := res.UnmarshalCBOR([]byte(id))

	return res, err
}
