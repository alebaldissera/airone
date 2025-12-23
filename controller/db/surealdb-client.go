package db

import (
	"context"
	"fmt"

	"github.com/alebaldissera/airone/controller/config"
	"github.com/surrealdb/surrealdb.go"
)

type SurrealDBClient struct {
	DB *surrealdb.DB
}

func Init(ctx context.Context) error {

	db, err := surrealdb.FromEndpointURLString(ctx, fmt.Sprintf("ws://%s:%d/rpc", config.Config().Database.Host, config.Config().Database.Port))
	if err != nil {
		return err
	}

	if _, err = db.SignIn(ctx, surrealdb.Auth{
		Username: config.Config().Database.Username,
		Password: config.Config().Database.Password,
	}); err != nil {
		return err
	}

	if err := db.Use(ctx, "airone", "controller"); err != nil {
		return nil
	}

	Database = &SurrealDBClient{
		DB: db,
	}
	return nil
}

// Adds here all methods to interact with the database, the public interface should match DBClient
