package handlers

// import (
// 	"encoding/json"
// 	"log/slog"
// 	"net/http"

// 	"github.com/alebaldissera/airone/controller/constants"
// 	"github.com/alebaldissera/airone/controller/db"
// 	"github.com/alebaldissera/airone/controller/utils"
// 	runnermanifest "github.com/alebaldissera/airone/shared-types/runner-manifest"
// 	"go.opentelemetry.io/otel"
// 	"go.opentelemetry.io/otel/codes"
// )

// var tracer = otel.GetTracerProvider().Tracer(constants.OTEL_NAME)

// func ListRunners(res http.ResponseWriter, req *http.Request) {
// 	ctx, span := tracer.Start(req.Context(), "create runner")
// 	defer span.End()

// 	runners, err := db.Database.ListRunners(ctx)
// 	if err != nil {
// 		span.SetStatus(codes.Error, "unable to list runners")
// 		slog.ErrorContext(ctx, err.Error())
// 		res.WriteHeader(500)
// 		res.Write([]byte("internal server error"))
// 		return
// 	}

// 	res.WriteHeader(200)
// 	res.Write(utils.IgnoreError(json.Marshal(runners)))
// 	span.SetStatus(codes.Ok, "runners listed")
// }

// func CreateRunner(res http.ResponseWriter, req *http.Request) {
// 	ctx, span := tracer.Start(req.Context(), "create runner")
// 	defer span.End()

// 	var runner runnermanifest.RunnerManifestBase

// 	decoder := json.NewDecoder(req.Body)
// 	if err := decoder.Decode(&runner); err != nil {
// 		slog.ErrorContext(ctx, err.Error())
// 		res.WriteHeader(400)
// 		res.Write([]byte("Invalid body"))
// 		slog.ErrorContext(ctx, err.Error())
// 		span.SetStatus(codes.Error, "unable to decode body")
// 		return
// 	}

// 	record, err := db.Database.AddRunner(req.Context(), &runner)
// 	if err == db.RecordAlreadyExistsError {
// 		res.WriteHeader(409)
// 		res.Write([]byte(err.Error()))
// 		slog.ErrorContext(ctx, err.Error())
// 		span.SetStatus(codes.Error, "runner already present")
// 		return
// 	} else if err != nil {
// 		res.WriteHeader(500)
// 		res.Write([]byte(err.Error()))
// 		slog.ErrorContext(ctx, err.Error())
// 		span.SetStatus(codes.Error, "unknown error")
// 		return
// 	}

// 	responseBody, _ := json.Marshal(record)

// 	res.WriteHeader(200)
// 	res.Write(responseBody)
// 	span.SetStatus(codes.Ok, "runner registered successfully")
// }

// func RemoveRunner(res http.ResponseWriter, req *http.Request) {
// 	ctx, span := tracer.Start(req.Context(), "remove runner")
// 	defer span.End()

// 	id := req.PathValue("id")

// 	if err := db.Database.RemoveRunner(ctx, id); err == db.NoRecordDeleted {
// 		span.SetStatus(codes.Error, "no record to delete")
// 		slog.ErrorContext(ctx, err.Error())

// 		res.WriteHeader(404)
// 		res.Write([]byte("not found"))

// 		return
// 	} else if err != nil {
// 		span.SetStatus(codes.Error, "unable to delete record")
// 		slog.ErrorContext(ctx, err.Error())

// 		res.WriteHeader(500)
// 		res.Write([]byte(err.Error()))

// 		return
// 	}

// 	res.WriteHeader(204)
// 	span.SetStatus(codes.Ok, "runners listed")
// }
