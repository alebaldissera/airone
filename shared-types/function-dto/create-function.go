package functiondto

import "encoding/json"

type CreateFunctionDto struct {
	Name    string `json:"name"`
	Memory  int    `json:"memory,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
	Runtime string `json:"runtime"`
}

func (dto *CreateFunctionDto) UnmarshallJSON(data []byte) error {
	// Set default values
	dto.Memory = 128
	dto.Timeout = 30

	type tempDto CreateFunctionDto
	return json.Unmarshal(data, (*tempDto)(dto))
}
