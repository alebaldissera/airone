package handlers

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/alebaldissera/airone/controller/db"
	"github.com/alebaldissera/airone/controller/utils"
	"github.com/alebaldissera/airone/controller/workers"
	runnerclient "github.com/alebaldissera/airone/go-clients/runner"
	"go.opentelemetry.io/otel/codes"
)

func InvokeFunction(res http.ResponseWriter, req *http.Request) {
	ctx, span := tracer.Start(req.Context(), "invoke function")
	defer span.End()

	runner, err := workers.GetWorker()
	if err != nil {
		span.SetStatus(codes.Error, "no worker available")
		res.WriteHeader(500)
		res.Write([]byte("no worker available"))
		return
	}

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

	endpoint := runnerclient.GetEndpoint(runner.Manifest.Host, runner.Manifest.Port)

	slog.InfoContext(ctx, fmt.Sprintf("running function %s in runner %s with image %s", name, endpoint, manifest.Image))

	err, invokeResponse := runnerclient.InvokeFunction(endpoint, manifest.Name, manifest.Image, payload, manifest.Timeout)

	if err != nil {
		span.SetStatus(codes.Error, "unable to invoke function")
		slog.ErrorContext(ctx, err.Error())

		res.WriteHeader(500)
		res.Write([]byte("unable to invoke function"))
		return
	}

	res.WriteHeader(200)
	res.Write([]byte(invokeResponse))
	span.SetStatus(codes.Ok, "function invoked")
}
