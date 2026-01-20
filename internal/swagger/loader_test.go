package swagger

import "testing"

func TestListEndpoints(t *testing.T) {
	doc, err := LoadFromFile("testdata/simple.yaml")
	if err != nil {
		t.Fatalf("failed to load spec: %v", err)
	}
	endpoints := doc.ListEndpoints()
	if len(endpoints) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(endpoints))
	}
}

func TestEndpointDetails(t *testing.T) {
	doc, err := LoadFromFile("testdata/simple.yaml")
	if err != nil {
		t.Fatalf("failed to load spec: %v", err)
	}
	details, err := doc.EndpointDetails("POST", "/pets")
	if err != nil {
		t.Fatalf("failed to get details: %v", err)
	}
	if details.OperationID != "createPet" {
		t.Fatalf("expected operationId createPet, got %s", details.OperationID)
	}
	if len(details.RequestBodies) == 0 {
		t.Fatalf("expected request body")
	}
	if len(details.Responses) == 0 {
		t.Fatalf("expected responses")
	}
}
