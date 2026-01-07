package handlers

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/alebaldissera/airone/controller/constants"
	"github.com/alebaldissera/airone/controller/db"
	"github.com/alebaldissera/airone/controller/utils"
	"github.com/alebaldissera/airone/controller/workers"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

var tracer = otel.GetTracerProvider().Tracer(constants.OTEL_NAME)

func InvokeFunction(res http.ResponseWriter, req *http.Request) {
	ctx, span := tracer.Start(req.Context(), "invoke function")
	defer span.End()

	name := req.PathValue("name")
	if name == "" {
		span.SetStatus(codes.Error, "invalid function name")
		res.WriteHeader(400)
		res.Write([]byte("invalid function name"))
		return
	}

	manifest, err := db.Database.GetFunction(ctx, name)
	if err != nil {
		span.SetStatus(codes.Error, "function not found")
		res.WriteHeader(404)
		res.Write([]byte("function not found"))
		return
	}

	payload := string(utils.IgnoreError(io.ReadAll(req.Body)))

	invocation := workers.CreateInvocation(ctx, manifest, payload)
	workers.SendInvocation(invocation)
	span.AddEvent("invocation sent")

	select {
	case result := <-invocation.ResponseChannel:
		res.WriteHeader(200)
		res.Write([]byte(result))
		span.SetStatus(codes.Ok, "function invoked")
	case err = <-invocation.ErrorChannel:
		res.WriteHeader(500)
		res.Write([]byte(err.Error()))
		slog.ErrorContext(ctx, err.Error())
		span.SetStatus(codes.Error, "invocation failed")
	case <-ctx.Done():
		res.WriteHeader(500)
		res.Write([]byte("unknown error"))
		span.SetStatus(codes.Error, "unknown error")
	}
}
