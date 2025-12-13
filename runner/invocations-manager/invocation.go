package invocationsmanager

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

type Invoke struct {
	Payload            string
	Id                 string
	Result             chan string
	FunctionInstanceId string
}

type InvocationEvent struct {
	Payload string `json:"payload"`
	Id      string `json:"id"`
}

var invocations map[string]*Invoke = make(map[string]*Invoke)

func AddInvocation(ctx context.Context, payload string) *Invoke {
	tracer := otel.GetTracerProvider().Tracer("github.com/alebaldissera/airone/runner")
	_, span := tracer.Start(ctx, "add invocation")
	defer span.End()

	id := uuid.NewString()
	invocations[id] = &Invoke{
		Payload: payload,
		Id:      id,
		Result:  make(chan string),
	}

	return invocations[id]
}

func RetrieveInvocation(ctx context.Context, id string) (*Invoke, error) {
	tracer := otel.GetTracerProvider().Tracer("github.com/alebaldissera/airone/runner")
	ctx, span := tracer.Start(ctx, "retrieve invocation")
	defer span.End()

	i, ok := invocations[id]

	if !ok || i == nil {
		r := "invocation not found"
		slog.ErrorContext(ctx, r)
		span.SetStatus(codes.Error, r)
		return nil, errors.New(r)
	}

	return i, nil
}

func DeleteInvocation(ctx context.Context, id string) {
	tracer := otel.GetTracerProvider().Tracer("github.com/alebaldissera/airone/runner")
	_, span := tracer.Start(ctx, "add invocation")
	defer span.End()

	i, ok := invocations[id]

	if ok && i != nil {
		span.SetStatus(codes.Ok, "invocation deleted")
		close(i.Result)
		delete(invocations, id)
	} else {
		span.SetStatus(codes.Error, "invocation not found")
	}
}
