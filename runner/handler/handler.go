package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"

	funcmanager "github.com/alebaldissera/airone/runner/func-manager"
	invocationsmanager "github.com/alebaldissera/airone/runner/invocations-manager"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func HandleFunctionEvents(res http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	funcName := req.PathValue("name")
	slog.InfoContext(ctx, fmt.Sprintf("Client %s connected", funcName))

	res.Header().Set("Content-Type", "text/event-stream")
	res.Header().Set("Cache-Control", "no-cache")
	res.Header().Set("Connection", "keep-alive")

	// You may need this locally for CORS requests
	res.Header().Set("Access-Control-Allow-Origin", "*")

	invokeChannel, err := funcmanager.RegisterFunction(funcName)
	if err != nil {
		slog.ErrorContext(ctx, "Invalid function")
		return
	}

	// Create a channel for client disconnection
	clientGone := req.Context().Done()

	rc := http.NewResponseController(res)
	for {
		select {
		case <-clientGone:
			slog.InfoContext(ctx, fmt.Sprintf("Client %s disconnected", funcName))
			funcmanager.DeRegisterFunction(funcName)
			return
		case payload := <-invokeChannel:
			slog.InfoContext(ctx, fmt.Sprintf("Invoking function %s with payload %s", funcName, payload))
			_, err := fmt.Fprintf(res, "data: %s\n\n", payload)
			if err != nil {
				return
			}
			err = rc.Flush()
			if err != nil {
				return
			}
		}
	}
}

type InvokeBody struct {
	Payload string `json:"payload"`
}

func HandleInvokeFunction(res http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	tracer := otel.GetTracerProvider().Tracer("github.com/alebaldissera/airone/runner")
	funcName := req.PathValue("name")

	_, span := tracer.Start(ctx, "invoke function")
	defer span.End()
	span.SetName("Invoke function")
	span.SetAttributes(attribute.String("function", funcName))

	decoder := json.NewDecoder(req.Body)
	var body InvokeBody
	err := decoder.Decode(&body)
	if err != nil {
		span.SetStatus(codes.Error, "JSON decode error")
		log.Println(err)
		res.WriteHeader(http.StatusBadRequest)
		return
	}
	span.AddEvent("JSON decoded successfully")

	slog.InfoContext(ctx, fmt.Sprintf("Handling invoking %s function with payload %s", funcName, body.Payload))

	// start the listener
	span.AddEvent("Registered invocation")
	invocation := invocationsmanager.AddInvocation(body.Payload)
	defer invocationsmanager.DeleteInvocation(invocation.Id)

	timeout, err := funcmanager.InvokeFunction(funcName, invocation.Id, body.Payload)
	slog.DebugContext(ctx, fmt.Sprintf("Function %s has %ds timeout", funcName, timeout))
	if err != nil {
		fmt.Println(err)
		span.SetStatus(codes.Error, "Unable to invoke function")
		res.WriteHeader(http.StatusInternalServerError)
		return
	}
	span.AddEvent("Invoked function")

	meter, _ := otel.GetMeterProvider().Meter("function_invocation").Int64Histogram("invocations")
	meter.Record(ctx, 1)
	slog.InfoContext(ctx, fmt.Sprintf("Event sent for function %s", funcName))

	res.Header().Set("Cache-Control", "no-cache")
	res.Header().Set("Connection", "keep-alive")

	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	select {
	case response := <-invocation.Result:
		res.WriteHeader(http.StatusOK)
		res.Write([]byte(response))
		span.SetStatus(codes.Ok, "Function executed successfully")
	case <-timeoutCtx.Done():
		span.SetStatus(codes.Error, "Timeout")
		res.WriteHeader(http.StatusInternalServerError)
		res.Write([]byte("function timeout"))
		return
	}
}

type ResponseBody struct {
	Response string `json:"response"`
}

func HandleFunctionResponse(res http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	invocation, err := invocationsmanager.RetrieveInvocation(id)

	if err != nil {
		res.WriteHeader(http.StatusNotFound)
		return
	}

	decoder := json.NewDecoder(req.Body)
	var body ResponseBody
	err = decoder.Decode(&body)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	invocation.Result <- body.Response
	res.WriteHeader(http.StatusOK)
}
