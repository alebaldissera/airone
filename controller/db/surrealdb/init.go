package surrealdb

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/alebaldissera/airone/controller/config"
	"github.com/alebaldissera/airone/controller/constants"
	controllerDb "github.com/alebaldissera/airone/controller/db"
	"github.com/surrealdb/surrealdb.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

var tracer = otel.GetTracerProvider().Tracer(constants.OTEL_NAME)

func Init(ctx context.Context) error {
	ctx, span := tracer.Start(ctx, "init surrealdb")
	defer span.End()

	db, err := surrealdb.FromEndpointURLString(ctx, fmt.Sprintf("ws://%s:%d/rpc", config.Config().Database.Host, config.Config().Database.Port))
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to connect")
		return err
	}

	if _, err = db.SignIn(ctx, surrealdb.Auth{
		Username: config.Config().Database.Username,
		Password: config.Config().Database.Password,
	}); err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to signin")
		return err
	}

	if err := db.Use(ctx, "airone", "controller"); err != nil {
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "unable to open namespace/database")
		return nil
	}

	controllerDb.Database = &SurrealDBClient{
		DB: db,
	}

	span.SetStatus(codes.Ok, "connected")
	return nil
}
