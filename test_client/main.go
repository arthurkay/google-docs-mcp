package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	binaryPath := os.Getenv("MCP_BINARY")
	if binaryPath == "" {
		binaryPath = "/home/arthur/go/bin/google-docs-mcp"
	}

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "test-client",
		Version: "1.0.0",
	}, nil)

	cmd := exec.Command(binaryPath)
	cmd.Env = append(os.Environ(), fmt.Sprintf("GOOGLE_APPLICATION_CREDENTIALS=%s", os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")))
	transport := &mcp.CommandTransport{
		Command: cmd,
	}

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect: %v\n", err)
		os.Exit(1)
	}
	defer session.Close()

	fmt.Println("=== Connected to MCP Server ===")
	fmt.Println()

	// List tools
	fmt.Println("Available tools:")
	tools, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to list tools: %v\n", err)
		os.Exit(1)
	}

	for _, tool := range tools.Tools {
		fmt.Printf("  - %s: %s\n", tool.Name, tool.Description)
	}
	fmt.Println()

	// Test list_documents
	fmt.Println("Testing list_documents tool...")
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "list_documents",
		Arguments: map[string]any{
			"limit": 5,
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to call list_documents: %v\n", err)
		os.Exit(1)
	}

	var output struct {
		Result string `json:"result"`
	}
	if len(result.Content) > 0 {
		if tc, ok := result.Content[0].(*mcp.TextContent); ok {
			output.Result = tc.Text
		}
	}

	// Parse and pretty-print the JSON result
	var docs []struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Modified string `json:"modified"`
		URL      string `json:"url"`
	}
	if err := json.Unmarshal([]byte(output.Result), &docs); err == nil {
		if len(docs) == 0 {
			fmt.Println("  No documents found (this is expected for a new setup)")
		} else {
			fmt.Printf("  Found %d documents:\n", len(docs))
			for _, d := range docs {
				fmt.Printf("    - %s: %s\n", d.ID[:10]+"...", d.Title)
			}
		}
	} else {
		fmt.Printf("  Result: %s\n", output.Result)
	}

	fmt.Println()
	fmt.Println("=== Test Complete ===")
}