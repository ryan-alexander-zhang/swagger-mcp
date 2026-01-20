package swagger

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Document wraps a parsed OpenAPI document (JSON/YAML).
type Document struct {
	raw map[string]any
}

// LoadFromFile loads an OpenAPI/Swagger document from disk (JSON or YAML).
func LoadFromFile(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read spec: %w", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		converted, yamlErr := parseYAML(data)
		if yamlErr != nil {
			return nil, fmt.Errorf("parse spec: %w", yamlErr)
		}
		raw = converted
	}
	return &Document{raw: raw}, nil
}

// ListEndpoints returns a summary list of operations.
func (doc *Document) ListEndpoints() []EndpointSummary {
	paths := doc.paths()
	if paths == nil {
		return nil
	}
	var endpoints []EndpointSummary
	for path, value := range paths {
		item, ok := value.(map[string]any)
		if !ok {
			continue
		}
		for method, op := range operationsForPath(item) {
			operation, ok := op.(map[string]any)
			if !ok {
				continue
			}
			endpoints = append(endpoints, EndpointSummary{
				Method:      strings.ToUpper(method),
				Path:        path,
				Summary:     stringValue(operation["summary"]),
				OperationID: stringValue(operation["operationId"]),
			})
		}
	}
	return endpoints
}

// EndpointDetails returns details for the specified method and path.
func (doc *Document) EndpointDetails(method, path string) (*EndpointDetails, error) {
	paths := doc.paths()
	if paths == nil {
		return nil, errors.New("spec is not loaded")
	}
	pathItemRaw, ok := paths[path]
	if !ok {
		return nil, fmt.Errorf("path not found: %s", path)
	}
	pathItem, ok := pathItemRaw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid path item for %s", path)
	}
	method = strings.ToUpper(method)
	operationRaw := operationForMethod(pathItem, method)
	if operationRaw == nil {
		return nil, fmt.Errorf("method not found: %s %s", method, path)
	}
	operation, ok := operationRaw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid operation for %s %s", method, path)
	}
	return &EndpointDetails{
		Method:        method,
		Path:          path,
		Summary:       stringValue(operation["summary"]),
		Description:   stringValue(operation["description"]),
		OperationID:   stringValue(operation["operationId"]),
		Parameters:    buildParameters(pathItem, operation),
		RequestBodies: buildRequestBodies(operation),
		Responses:     buildResponses(operation),
	}, nil
}

func (doc *Document) paths() map[string]any {
	if doc == nil || doc.raw == nil {
		return nil
	}
	paths, ok := doc.raw["paths"].(map[string]any)
	if !ok {
		return nil
	}
	return paths
}

func operationsForPath(item map[string]any) map[string]any {
	ops := map[string]any{}
	for key, value := range item {
		lower := strings.ToLower(key)
		switch lower {
		case "get", "post", "put", "delete", "patch", "head", "options", "trace":
			ops[lower] = value
		}
	}
	return ops
}

func operationForMethod(item map[string]any, method string) any {
	return item[strings.ToLower(method)]
}

func buildParameters(pathItem, operation map[string]any) []ParameterInfo {
	var params []ParameterInfo
	collectParams := func(value any) {
		list, ok := value.([]any)
		if !ok {
			return
		}
		for _, entry := range list {
			param, ok := entry.(map[string]any)
			if !ok {
				continue
			}
			params = append(params, ParameterInfo{
				Name:        stringValue(param["name"]),
				In:          stringValue(param["in"]),
				Description: stringValue(param["description"]),
				Required:    boolValue(param["required"]),
				Schema:      rawJSON(param["schema"]),
			})
		}
	}
	collectParams(pathItem["parameters"])
	collectParams(operation["parameters"])
	return params
}

func buildRequestBodies(operation map[string]any) []RequestBodyInfo {
	requestBody, ok := operation["requestBody"].(map[string]any)
	if !ok {
		return nil
	}
	required := boolValue(requestBody["required"])
	content, ok := requestBody["content"].(map[string]any)
	if !ok {
		return nil
	}
	var bodies []RequestBodyInfo
	for contentType, mediaRaw := range content {
		media, ok := mediaRaw.(map[string]any)
		if !ok {
			continue
		}
		bodies = append(bodies, RequestBodyInfo{
			ContentType: contentType,
			Required:    required,
			Schema:      rawJSON(media["schema"]),
		})
	}
	return bodies
}

func buildResponses(operation map[string]any) []ResponseInfo {
	responsesRaw, ok := operation["responses"].(map[string]any)
	if !ok {
		return nil
	}
	var responses []ResponseInfo
	for status, respRaw := range responsesRaw {
		resp, ok := respRaw.(map[string]any)
		if !ok {
			continue
		}
		description := stringValue(resp["description"])
		content, ok := resp["content"].(map[string]any)
		if !ok || len(content) == 0 {
			responses = append(responses, ResponseInfo{
				StatusCode:  status,
				Description: description,
			})
			continue
		}
		for contentType, mediaRaw := range content {
			media, ok := mediaRaw.(map[string]any)
			if !ok {
				continue
			}
			responses = append(responses, ResponseInfo{
				StatusCode:  status,
				Description: description,
				ContentType: contentType,
				Schema:      rawJSON(media["schema"]),
			})
		}
	}
	return responses
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	if str, ok := value.(string); ok {
		return str
	}
	return fmt.Sprintf("%v", value)
}

func boolValue(value any) bool {
	if value == nil {
		return false
	}
	if b, ok := value.(bool); ok {
		return b
	}
	return false
}

func rawJSON(value any) json.RawMessage {
	if value == nil {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return data
}
