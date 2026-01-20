package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/example/swagger-mcp/internal/mcp"
	"github.com/example/swagger-mcp/internal/swagger"
)

func main() {
	specPath := flag.String("spec", os.Getenv("SWAGGER_SPEC_PATH"), "Path to Swagger/OpenAPI spec (JSON or YAML)")
	flag.Parse()

	if *specPath == "" {
		fmt.Fprintln(os.Stderr, "spec path is required via --spec or SWAGGER_SPEC_PATH")
		os.Exit(1)
	}

	doc, err := swagger.LoadFromFile(*specPath)
	if err != nil {
		log.Fatalf("failed to load spec: %v", err)
	}

	handler := mcp.NewSwaggerHandler(doc)
	server := mcp.NewServer(os.Stdin, os.Stdout, handler)
	if err := server.Serve(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
