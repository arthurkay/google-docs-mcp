package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	httpClient, err := newHTTPClient(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create Google HTTP client: %v\n", err)
		os.Exit(1)
	}

	gc, err := NewGoogleClient(ctx, httpClient)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create Google client: %v\n", err)
		os.Exit(1)
	}

	ctx = context.WithValue(ctx, contextKey{}, gc)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "google-docs-mcp",
		Version: "1.0.0",
	}, nil)

	RegisterTools(server)

	log.Println("Starting Google Docs MCP server...")
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
