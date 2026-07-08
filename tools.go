package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Output struct {
	Result string `json:"result"`
}

func handleCreateDocument(ctx context.Context, req *mcp.CallToolRequest, input CreateDocumentInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	docID, err := gc.CreateDocument(ctx, input.Title)
	if err != nil {
		return nil, Output{}, fmt.Errorf("creating document: %w", err)
	}

	return nil, Output{Result: fmt.Sprintf("Created document with ID: %s", docID)}, nil
}

func handleReadDocument(ctx context.Context, req *mcp.CallToolRequest, input ReadDocumentInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	content, err := gc.GetDocument(ctx, input.DocumentID)
	if err != nil {
		return nil, Output{}, fmt.Errorf("reading document: %w", err)
	}

	return nil, Output{Result: content}, nil
}

func handleWriteDocument(ctx context.Context, req *mcp.CallToolRequest, input WriteDocumentInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	if err := gc.WriteDocument(ctx, input.DocumentID, input.Content); err != nil {
		return nil, Output{}, fmt.Errorf("writing document: %w", err)
	}

	return nil, Output{Result: "Document content replaced successfully"}, nil
}

func handleAppendDocument(ctx context.Context, req *mcp.CallToolRequest, input AppendDocumentInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	if err := gc.AppendDocument(ctx, input.DocumentID, input.Content); err != nil {
		return nil, Output{}, fmt.Errorf("appending to document: %w", err)
	}

	return nil, Output{Result: "Content appended successfully"}, nil
}

func handleSearchDocuments(ctx context.Context, req *mcp.CallToolRequest, input SearchDocumentsInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	results, err := gc.SearchDocuments(ctx, input.Query)
	if err != nil {
		return nil, Output{}, fmt.Errorf("searching documents: %w", err)
	}

	data, _ := json.MarshalIndent(results, "", "  ")
	return nil, Output{Result: string(data)}, nil
}

func handleListDocuments(ctx context.Context, req *mcp.CallToolRequest, input ListDocumentsInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	query := ""
	if input.Query != nil {
		query = *input.Query
	}
	limit := 10
	if input.Limit != nil && *input.Limit > 0 {
		limit = *input.Limit
	}

	results, err := gc.ListDocuments(ctx, query, limit)
	if err != nil {
		return nil, Output{}, fmt.Errorf("listing documents: %w", err)
	}

	if len(results) > limit {
		results = results[:limit]
	}

	data, _ := json.MarshalIndent(results, "", "  ")
	return nil, Output{Result: string(data)}, nil
}

func handleDeleteDocument(ctx context.Context, req *mcp.CallToolRequest, input DeleteDocumentInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	if err := gc.DeleteDocument(ctx, input.DocumentID); err != nil {
		return nil, Output{}, fmt.Errorf("deleting document: %w", err)
	}

	return nil, Output{Result: fmt.Sprintf("Document %s moved to trash", input.DocumentID)}, nil
}

func handleCreateSheet(ctx context.Context, req *mcp.CallToolRequest, input CreateSheetInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	sheetID, err := gc.CreateSheet(ctx, input.Title)
	if err != nil {
		return nil, Output{}, fmt.Errorf("creating sheet: %w", err)
	}

	return nil, Output{Result: fmt.Sprintf("Created sheet with ID: %s", sheetID)}, nil
}

func handleReadSheet(ctx context.Context, req *mcp.CallToolRequest, input ReadSheetInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	sheetName := "Sheet1"
	if input.SheetName != "" {
		sheetName = input.SheetName
	}

	content, err := gc.GetSheet(ctx, input.SpreadsheetID, sheetName)
	if err != nil {
		return nil, Output{}, fmt.Errorf("reading sheet: %w", err)
	}

	return nil, Output{Result: content}, nil
}

func handleWriteSheet(ctx context.Context, req *mcp.CallToolRequest, input WriteSheetInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	sheetName := "Sheet1"
	if input.SheetName != "" {
		sheetName = input.SheetName
	}

	if err := gc.WriteSheet(ctx, input.SpreadsheetID, input.Content, sheetName); err != nil {
		return nil, Output{}, fmt.Errorf("writing sheet: %w", err)
	}

	return nil, Output{Result: "Sheet content replaced successfully"}, nil
}

func handleListSheets(ctx context.Context, req *mcp.CallToolRequest, input ListSheetsInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	query := ""
	if input.Query != nil {
		query = *input.Query
	}
	limit := 10
	if input.Limit != nil && *input.Limit > 0 {
		limit = *input.Limit
	}

	results, err := gc.ListSheets(ctx, query, limit)
	if err != nil {
		return nil, Output{}, fmt.Errorf("listing sheets: %w", err)
	}

	data, _ := json.MarshalIndent(results, "", "  ")
	return nil, Output{Result: string(data)}, nil
}

func handleDeleteSheet(ctx context.Context, req *mcp.CallToolRequest, input DeleteSheetInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	if err := gc.DeleteSheet(ctx, input.SpreadsheetID); err != nil {
		return nil, Output{}, fmt.Errorf("deleting sheet: %w", err)
	}

	return nil, Output{Result: fmt.Sprintf("Sheet %s moved to trash", input.SpreadsheetID)}, nil
}

func handleSearchSheets(ctx context.Context, req *mcp.CallToolRequest, input SearchSheetsInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	results, err := gc.SearchSheets(ctx, input.Query)
	if err != nil {
		return nil, Output{}, fmt.Errorf("searching sheets: %w", err)
	}

	data, _ := json.MarshalIndent(results, "", "  ")
	return nil, Output{Result: string(data)}, nil
}

func handleAppendSheet(ctx context.Context, req *mcp.CallToolRequest, input AppendSheetInput) (*mcp.CallToolResult, Output, error) {
	gc, err := clientFromContext(ctx)
	if err != nil {
		return nil, Output{}, err
	}

	sheetName := "Sheet1"
	if input.SheetName != "" {
		sheetName = input.SheetName
	}

	if err := gc.AppendSheet(ctx, input.SpreadsheetID, input.Content, sheetName); err != nil {
		return nil, Output{}, fmt.Errorf("appending to sheet: %w", err)
	}

	return nil, Output{Result: "Rows appended successfully"}, nil
}

func RegisterTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_document",
		Description: "Create a new Google Doc with the given title",
	}, handleCreateDocument)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "read_document",
		Description: "Read the content of a Google Doc by its document ID",
	}, handleReadDocument)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "write_document",
		Description: "Replace the entire body content of a Google Doc with new content",
	}, handleWriteDocument)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "append_document",
		Description: "Append text to the end of a Google Doc",
	}, handleAppendDocument)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_documents",
		Description: "Search across Google Docs by full-text query",
	}, handleSearchDocuments)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_documents",
		Description: "List recent Google Docs, optionally filtered by a search query",
	}, handleListDocuments)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_document",
		Description: "Move a Google Doc to trash by its document ID",
	}, handleDeleteDocument)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_sheet",
		Description: "Create a new Google Sheet with the given title",
	}, handleCreateSheet)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "read_sheet",
		Description: "Read the content of a Google Sheet by its spreadsheet ID",
	}, handleReadSheet)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "write_sheet",
		Description: "Replace the entire content of a Google Sheet with new tab-separated values",
	}, handleWriteSheet)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_sheets",
		Description: "List recent Google Sheets, optionally filtered by a search query",
	}, handleListSheets)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_sheet",
		Description: "Move a Google Sheet to trash by its spreadsheet ID",
	}, handleDeleteSheet)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_sheets",
		Description: "Search across Google Sheets by name",
	}, handleSearchSheets)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "append_sheet",
		Description: "Append rows to a Google Sheet (adds new rows at the end)",
	}, handleAppendSheet)
}
