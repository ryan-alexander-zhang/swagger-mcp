package swagger

import "encoding/json"

// EndpointSummary describes a minimal view of an API operation.
type EndpointSummary struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Summary     string `json:"summary,omitempty"`
	OperationID string `json:"operationId,omitempty"`
}

// EndpointDetails describes detailed information for a specific operation.
type EndpointDetails struct {
	Method        string            `json:"method"`
	Path          string            `json:"path"`
	Summary       string            `json:"summary,omitempty"`
	Description   string            `json:"description,omitempty"`
	OperationID   string            `json:"operationId,omitempty"`
	Parameters    []ParameterInfo   `json:"parameters,omitempty"`
	RequestBodies []RequestBodyInfo `json:"requestBodies,omitempty"`
	Responses     []ResponseInfo    `json:"responses,omitempty"`
}

// ParameterInfo describes a parameter defined on an operation or path.
type ParameterInfo struct {
	Name        string          `json:"name"`
	In          string          `json:"in"`
	Description string          `json:"description,omitempty"`
	Required    bool            `json:"required"`
	Schema      json.RawMessage `json:"schema,omitempty"`
}

// RequestBodyInfo describes request bodies and their schemas.
type RequestBodyInfo struct {
	ContentType string          `json:"contentType"`
	Required    bool            `json:"required"`
	Schema      json.RawMessage `json:"schema,omitempty"`
}

// ResponseInfo describes responses and their schemas.
type ResponseInfo struct {
	StatusCode  string          `json:"statusCode"`
	Description string          `json:"description,omitempty"`
	ContentType string          `json:"contentType,omitempty"`
	Schema      json.RawMessage `json:"schema,omitempty"`
}
