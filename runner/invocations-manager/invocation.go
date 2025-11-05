package invocationsmanager

import (
	"errors"

	"github.com/google/uuid"
)

type Invoke struct {
	Payload string
	Id      string
	Result  chan string
}

type InvocationEvent struct {
	Payload string `json:"payload"`
	Id      string `json:"id"`
}

var invocations map[string]*Invoke = make(map[string]*Invoke)

func AddInvocation(payload string) *Invoke {
	id := uuid.NewString()
	invocations[id] = &Invoke{
		Payload: payload,
		Id:      id,
		Result:  make(chan string),
	}

	return invocations[id]
}

func RetrieveInvocation(id string) (*Invoke, error) {
	i, ok := invocations[id]

	if !ok || i == nil {
		return nil, errors.New("invocation not found")
	}

	return i, nil
}

func DeleteInvocation(id string) {
	i, ok := invocations[id]

	if ok && i != nil {
		close(i.Result)
		delete(invocations, id)
	}
}
