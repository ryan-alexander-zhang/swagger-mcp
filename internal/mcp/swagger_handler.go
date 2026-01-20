package mcp

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/example/swagger-mcp/internal/swagger"
)

type SwaggerHandler struct {
	doc *swagger.Document
}

func NewSwaggerHandler(doc *swagger.Document) *SwaggerHandler {
	return &SwaggerHandler{doc: doc}
}

func (h *SwaggerHandler) ListTools() ([]Tool, error) {
	return []Tool{
		{
			Name:        "swagger.list_endpoints",
			Description: "List all API endpoints in the Swagger/OpenAPI document.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "swagger.get_endpoint_details",
			Description: "Get detailed information for a specific endpoint.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"method": map[string]any{
						"type":        "string",
						"description": "HTTP method, e.g. GET, POST",
					},
					"path": map[string]any{
						"type":        "string",
						"description": "Path as defined in the spec, e.g. /pets/{id}",
					},
				},
				"required": []string{"method", "path"},
			},
		},
	}, nil
}

func (h *SwaggerHandler) CallTool(name string, arguments map[string]any) (ToolCallResult, error) {
	switch name {
	case "swagger.list_endpoints":
		endpoints := h.doc.ListEndpoints()
		payload, err := json.MarshalIndent(endpoints, "", "  ")
		if err != nil {
			return ToolCallResult{}, err
		}
		return ToolCallResult{
			Content: []ToolResultContent{{
				Type: "text",
				Text: string(payload),
			}},
		}, nil
	case "swagger.get_endpoint_details":
		method, _ := arguments["method"].(string)
		path, _ := arguments["path"].(string)
		if method == "" || path == "" {
			return ToolCallResult{}, errors.New("method and path are required")
		}
		details, err := h.doc.EndpointDetails(method, path)
		if err != nil {
			return ToolCallResult{}, err
		}
		payload, err := json.MarshalIndent(details, "", "  ")
		if err != nil {
			return ToolCallResult{}, err
		}
		return ToolCallResult{
			Content: []ToolResultContent{{
				Type: "text",
				Text: string(payload),
			}},
		}, nil
	default:
		return ToolCallResult{}, fmt.Errorf("unknown tool: %s", name)
	}
}
