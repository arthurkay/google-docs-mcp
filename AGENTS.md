# AGENTS.md — Replicating the Google Docs MCP Server

This document is a step-by-step plan for an AI agent to build this MCP server from scratch. Follow each phase in order.

---

## Overview

Build a Go-based MCP (Model Context Protocol) server that exposes 14 tools for managing Google Docs and Google Sheets. The server communicates over stdio using JSON-RPC and authenticates via a Google Cloud service account.

### Architecture

```
AI Agent (opencode, Claude, etc.)
    |
    | stdio (JSON-RPC / MCP protocol)
    |
MCP Server (this binary)
    |
    | Google APIs (Docs, Sheets, Drive)
    |
Google Cloud (service account)
```

---

## Prerequisites

Before writing code, confirm these are available:

1. **Go 1.25+** installed
2. **Google Cloud project** with these APIs enabled:
   - Google Docs API
   - Google Sheets API
   - Google Drive API
3. **Service account** created with a JSON key file
4. Documents shared with the service account email

---

## Phase 1: Project Scaffolding

### Step 1.1 — Initialize the Go module

```bash
mkdir google-docs-mcp && cd google-docs-mcp
go mod init google-docs-mcp
```

### Step 1.2 — Install dependencies

```bash
go get github.com/modelcontextprotocol/go-sdk
go get golang.org/x/oauth2
go get google.golang.org/api/docs/v1
go get google.golang.org/api/drive/v3
go get google.golang.org/api/sheets/v4
go get google.golang.org/api/option
```

### Step 1.3 — Create file structure

```
google-docs-mcp/
├── main.go           # Entry point
├── auth.go           # Service account JWT authentication
├── context.go        # Context key for passing GoogleClient
├── google.go         # Google Docs/Drive/Sheets API wrapper
├── tools.go          # MCP tool registration and handlers
├── types.go          # Input structs with jsonschema tags
├── go.mod
├── .gitignore
└── test_client/
    └── main.go       # Programmatic test client
```

### Step 1.4 — Create `.gitignore`

```gitignore
# Binary
google-docs-mcp
google-docs-mcp-linux
google-docs-mcp-mac
google-docs-mcp.exe

# Credentials (NEVER commit these)
credentials.json
*.json.key

# Go build artifacts
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out

# Dependency directory
vendor/

# IDE
.vscode/
.idea/
*.swp
*.swo
*~
```

---

## Phase 2: Authentication (`auth.go`)

### Step 2.1 — Implement JWT auth

Create `auth.go` with:

- Two constants for OAuth scopes:
  - `docsScope = "https://www.googleapis.com/auth/documents"`
  - `driveScope = "https://www.googleapis.com/auth/drive"`
- A function `newHTTPClient(ctx context.Context) (*http.Client, error)` that:
  1. Reads `GOOGLE_APPLICATION_CREDENTIALS` env var (fallback: `credentials.json`)
  2. Reads the JSON file
  3. Calls `google.JWTConfigFromJSON(data, docsScope, driveScope)`
  4. Returns `config.Client(ctx)`

**Key detail**: The same HTTP client is reused for Docs, Drive, and Sheets APIs.

---

## Phase 3: Context Helper (`context.go`)

### Step 3.1 — Create context key pattern

Create `context.go` with:

- An empty struct `type contextKey struct{}` as the context key
- A function `clientFromContext(ctx context.Context) (*GoogleClient, error)` that extracts the `*GoogleClient` from context

---

## Phase 4: Google API Wrapper (`google.go`)

### Step 4.1 — Define the GoogleClient struct

```go
type GoogleClient struct {
    docsService   *docs.Service
    driveService  *drive.Service
    sheetsService *sheets.Service
}
```

### Step 4.2 — Implement `NewGoogleClient`

Creates all three Google API services from the shared `*http.Client`:

```go
func NewGoogleClient(ctx context.Context, client *http.Client) (*GoogleClient, error)
```

Each service uses `option.WithHTTPClient(client)`.

### Step 4.3 — Implement Google Docs methods

| Method | Signature | What it does |
|--------|-----------|--------------|
| `CreateDocument` | `(ctx, title) (string, error)` | `docsService.Documents.Create` → returns document ID |
| `GetDocument` | `(ctx, documentID) (string, error)` | `docsService.Documents.Get` → extracts text from `Body.Content[].Paragraph.Elements[].TextRun.Content` → returns `"Title: ...\n\n<text>"` |
| `WriteDocument` | `(ctx, documentID, content) error` | Two-step BatchUpdate: (1) `DeleteContentRange` on entire body, (2) `InsertText` at start index. Handles empty doc case (insert at index 1). |
| `AppendDocument` | `(ctx, documentID, content) error` | Get doc → find last `EndIndex` → `InsertText` at that position |
| `SearchDocuments` | `(ctx, query) ([]SearchResult, error)` | Drive query: `mimeType = 'application/vnd.google-apps.document' and fullText contains '<query>'` |
| `ListDocuments` | `(ctx, query, limit) ([]SearchResult, error)` | Drive query: `mimeType = 'application/vnd.google-apps.document' and trashed = false` + optional `fullText contains` |
| `DeleteDocument` | `(ctx, documentID) error` | Drive `Files.Update` with `Trashed: true` |

### Step 4.4 — Implement Google Sheets methods

| Method | Signature | What it does |
|--------|-----------|--------------|
| `CreateSheet` | `(ctx, title) (string, error)` | `sheetsService.Spreadsheets.Create` → returns spreadsheet ID |
| `GetSheet` | `(ctx, spreadsheetID, sheetName) (string, error)` | `sheetsService.Spreadsheets.Values.Get` with the given sheet name → formats rows as TSV → returns `"Sheet ID: ...\n\n<tsv data>"` |
| `WriteSheet` | `(ctx, spreadsheetID, content, sheetName) error` | (1) `Values.Clear` on sheet, (2) `Values.Update` with parsed TSV data (`ValueInputOption("RAW")`) |
| `AppendSheet` | `(ctx, spreadsheetID, content, sheetName) error` | `Values.Append` with `InsertDataOption("INSERT_ROWS")` to add rows at end |
| `SearchSheets` | `(ctx, query) ([]SearchResult, error)` | Drive query: `mimeType = 'application/vnd.google-apps-spreadsheet' and name contains '<query>'` |
| `ListSheets` | `(ctx, query, limit) ([]SearchResult, error)` | Drive query: `mimeType = 'application/vnd.google-apps-spreadsheet' and trashed = false` + optional `name contains` |
| `DeleteSheet` | `(ctx, spreadsheetID) error` | Drive `Files.List` with `Trashed: true` |

### Step 4.5 — Implement shared Drive helper

```go
func (g *GoogleClient) listDriveFiles(ctx context.Context, query string) ([]SearchResult, error)
```

Uses `driveService.Files.List().Q(query).Fields("files(id, name, modifiedTime, webViewLink)").PageSize(100)`.

### Step 4.6 — Define `SearchResult` struct

```go
type SearchResult struct {
    ID       string `json:"id"`
    Title    string `json:"title"`
    Modified string `json:"modified"`
    URL      string `json:"url"`
}
```

### TSV parsing pattern for Sheets

Both `WriteSheet` and `AppendSheet` use the same parsing:
```go
for _, line := range strings.Split(content, "\n") {
    if line == "" { continue }
    var row []interface{}
    for _, cell := range strings.Split(line, "\t") {
        row = append(row, cell)
    }
    data = append(data, row)
}
```

---

## Phase 5: Input Types (`types.go`)

### Step 5.1 — Define all input structs

Each struct uses `json` tags for serialization and `jsonschema` tags for MCP tool parameter schemas:

| Struct | Fields |
|--------|--------|
| `CreateDocumentInput` | `Title string` |
| `ReadDocumentInput` | `DocumentID string` |
| `WriteDocumentInput` | `DocumentID string`, `Content string` |
| `AppendDocumentInput` | `DocumentID string`, `Content string` |
| `SearchDocumentsInput` | `Query string` |
| `ListDocumentsInput` | `Query *string`, `Limit *int` |
| `DeleteDocumentInput` | `DocumentID string` |
| `CreateSheetInput` | `Title string` |
| `ReadSheetInput` | `SpreadsheetID string`, `SheetName *string` |
| `WriteSheetInput` | `SpreadsheetID string`, `Content string`, `SheetName *string` |
| `AppendSheetInput` | `SpreadsheetID string`, `Content string`, `SheetName *string` |
| `SearchSheetsInput` | `Query string` |
| `ListSheetsInput` | `Query *string`, `Limit *int` |
| `DeleteSheetInput` | `SpreadsheetID string` |

**Convention**: Optional fields use pointer types (`*string`, `*int`) with `omitempty`.

---

## Phase 6: MCP Tool Handlers (`tools.go`)

### Step 6.1 — Define Output struct

```go
type Output struct {
    Result string `json:"result"`
}
```

### Step 6.2 — Implement handlers

Every handler follows this pattern:
1. Extract `*GoogleClient` from context via `clientFromContext(ctx)`
2. Resolve defaults for optional params (e.g., `sheetName` defaults to `"Sheet1"`)
3. Call the corresponding `GoogleClient` method
4. Return `(*mcp.CallToolResult, Output, error)` — always return `nil` for the first value, populate `Output{Result: ...}`

For list/search handlers, marshal results to indented JSON:
```go
data, _ := json.MarshalIndent(results, "", "  ")
return nil, Output{Result: string(data)}, nil
```

### Step 6.3 — Create 14 handlers

**Document handlers (7):**
- `handleCreateDocument` → calls `CreateDocument`
- `handleReadDocument` → calls `GetDocument`
- `handleWriteDocument` → calls `WriteDocument`
- `handleAppendDocument` → calls `AppendDocument`
- `handleSearchDocuments` → calls `SearchDocuments`
- `handleListDocuments` → calls `ListDocuments` with defaults (query="", limit=10)
- `handleDeleteDocument` → calls `DeleteDocument`

**Sheet handlers (7):**
- `handleCreateSheet` → calls `CreateSheet`
- `handleReadSheet` → calls `GetSheet` with resolved `sheetName`
- `handleWriteSheet` → calls `WriteSheet` with resolved `sheetName`
- `handleAppendSheet` → calls `AppendSheet` with resolved `sheetName`
- `handleSearchSheets` → calls `SearchSheets`
- `handleListSheets` → calls `ListSheets` with defaults (query="", limit=10)
- `handleDeleteSheet` → calls `DeleteSheet`

### Step 6.4 — Implement `RegisterTools`

```go
func RegisterTools(server *mcp.Server) {
    mcp.AddTool(server, &mcp.Tool{
        Name:        "tool_name",
        Description: "Human-readable description",
    }, handleFunction)
    // ... repeat for all 14 tools
}
```

---

## Phase 7: Entry Point (`main.go`)

### Step 7.1 — Implement main

```go
func main() {
    ctx := context.Background()

    // 1. Create HTTP client from service account credentials
    httpClient, err := newHTTPClient(ctx)
    // handle error

    // 2. Create GoogleClient (Docs + Drive + Sheets services)
    gc, err := NewGoogleClient(ctx, httpClient)
    // handle error

    // 3. Store GoogleClient in context
    ctx = context.WithValue(ctx, contextKey{}, gc)

    // 4. Create MCP server
    server := mcp.NewServer(&mcp.Implementation{
        Name:    "google-docs-mcp",
        Version: "1.0.0",
    }, nil)

    // 5. Register all tools
    RegisterTools(server)

    // 6. Run over stdio
    log.Println("Starting Google Docs MCP server...")
    if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
        log.Fatalf("Server error: %v", err)
    }
}
```

---

## Phase 8: Build and Test

### Step 8.1 — Build

```bash
go build -o google-docs-mcp .
```

### Step 8.2 — Create test script (`test.sh`)

A bash script that:
1. Checks the binary exists
2. Checks credentials file exists
3. Tests initialize handshake via echo pipe
4. Tests tools/list to verify all 14 tools are registered

### Step 8.3 — Create programmatic test client (`test_client/main.go`)

A Go program that:
1. Connects to the MCP server using `mcp.CommandTransport`
2. Lists all tools via `session.ListTools`
3. Calls `list_documents` with limit=5

### Step 8.4 — Verify with test script

```bash
chmod +x test.sh
./test.sh
```

---

## Phase 9: Configuration

### Step 9.1 — Create `mcp.json` for opencode

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "google-docs": {
      "type": "local",
      "command": ["/path/to/google-docs-mcp"],
      "environment": {
        "GOOGLE_APPLICATION_CREDENTIALS": "/path/to/credentials.json"
      }
    }
  }
}
```

### Step 9.2 — Create `opencode.json.example`

A copy of the above with placeholder paths.

---

## Tool Reference

| # | Tool | Description |
|---|------|-------------|
| 1 | `create_document` | Create a new Google Doc with the given title |
| 2 | `read_document` | Read the content of a Google Doc by its document ID |
| 3 | `write_document` | Replace the entire body content of a Google Doc |
| 4 | `append_document` | Append text to the end of a Google Doc |
| 5 | `search_documents` | Search across Google Docs by full-text query |
| 6 | `list_documents` | List recent Google Docs |
| 7 | `delete_document` | Move a Google Doc to trash |
| 8 | `create_sheet` | Create a new Google Sheet with the given title |
| 9 | `read_sheet` | Read the content of a Google Sheet |
| 10 | `write_sheet` | Replace the entire content of a Google Sheet |
| 11 | `append_sheet` | Append rows to a Google Sheet |
| 12 | `search_sheets` | Search across Google Sheets by name |
| 13 | `list_sheets` | List recent Google Sheets |
| 14 | `delete_sheet` | Move a Google Sheet to trash |

---

## Implementation Notes

- **Sheets default tab**: All sheet operations default to `"Sheet1"` unless `sheet_name` is provided
- **TSV format**: Sheet content uses tab-separated values with newline-separated rows
- **Deletion**: All deletes are soft-delete (move to trash), not permanent
- **Drive search**: Docs use `fullText contains` (full-text search), Sheets use `name contains` (title search)
- **WriteDocument**: Uses a two-step BatchUpdate (delete range, then insert) to replace all content
- **AppendSheet**: Uses `Values.Append` with `INSERT_ROWS` insert data option to add new rows at the end
- **Error wrapping**: All errors use `fmt.Errorf("context: %w", err)` for stack traces
- **No comments in code**: Follow the convention of no comments unless explicitly asked
