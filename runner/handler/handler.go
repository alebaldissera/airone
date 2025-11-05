package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	funcmanager "github.com/alebaldissera/functions-orchestrator/runner/func-manager"
	invocationsmanager "github.com/alebaldissera/functions-orchestrator/runner/invocations-manager"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func HandleFunctionEvents(res http.ResponseWriter, req *http.Request) {
	funcName := req.PathValue("name")
	log.Printf("Client %s connected\n", funcName)

	res.Header().Set("Content-Type", "text/event-stream")
	res.Header().Set("Cache-Control", "no-cache")
	res.Header().Set("Connection", "keep-alive")

	// You may need this locally for CORS requests
	res.Header().Set("Access-Control-Allow-Origin", "*")

	invokeChannel, err := funcmanager.RegisterFunction(funcName)
	if err != nil {
		log.Println("Invalid function")
		return
	}

	// Create a channel for client disconnection
	clientGone := req.Context().Done()

	rc := http.NewResponseController(res)
	for {
		select {
		case <-clientGone:
			log.Printf("Client %s disconnected", funcName)
			funcmanager.DeRegisterFunction(funcName)
			return
		case payload := <-invokeChannel:
			log.Println("Invoking function", funcName, "with payload", payload)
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
	tracer := otel.GetTracerProvider().Tracer("github.com/alebaldissera/functions-orchestrator/runner")
	funcName := req.PathValue("name")

	ctx := context.Background()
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

	log.Printf("Handling invoking %s function with payload %s\n", funcName, body.Payload)

	// start the listener
	span.AddEvent("Registered invocation")
	invocation := invocationsmanager.AddInvocation(body.Payload)

	timeout, err := funcmanager.InvokeFunction(funcName, invocation.Id, body.Payload)
	if err != nil {
		fmt.Println(err)
		span.SetStatus(codes.Error, "Unable to invoke function")
		res.WriteHeader(http.StatusNotFound)
		return
	}
	span.AddEvent("Invoked function")

	meter, _ := otel.GetMeterProvider().Meter("function_invocation").Int64Histogram("invocations")
	meter.Record(ctx, 1)
	log.Println("Event sent for function", funcName)

	res.Header().Set("Cache-Control", "no-cache")
	res.Header().Set("Connection", "keep-alive")

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)

	select {
	case <-ctx.Done():
		span.SetStatus(codes.Error, "Timeout")
		cancel()
		res.WriteHeader(http.StatusInternalServerError)
	case response := <-invocation.Result:
		cancel() // stop the timeout
		invocationsmanager.DeleteInvocation(invocation.Id)
		res.WriteHeader(http.StatusOK)
		res.Write([]byte(response))
		span.SetStatus(codes.Ok, "Function executed successfully")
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
