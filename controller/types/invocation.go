package types

import "context"

type Invocation struct {
	FunctionName      string
	FunctionImage     string
	FunctionImageHash string
	Payload           string
	Timeout           int
	ResponseChannel   chan string
	ErrorChannel      chan error
	Context           context.Context
}
