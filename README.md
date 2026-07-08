# Google Docs MCP Server

A Model Context Protocol (MCP) server for reading and writing Google Docs and Sheets, written in Go.

This server exposes 13 tools that let any MCP-compatible AI agent create, read, write, search, list, and delete Google Docs and Sheets via a service account.

---

## Table of Contents

1. [How It Works](#how-it-works)
2. [Google Cloud Setup (API Keys)](#google-cloud-setup-api-keys)
3. [Build the Server](#build-the-server)
4. [Connect to Agent Harnesses](#connect-to-agent-harnesses)
5. [Available Tools](#available-tools)
6. [Environment Variables](#environment-variables)
7. [Troubleshooting](#troubleshooting)

---

## How It Works

```
┌─────────────────┐      stdio (JSON-RPC)      ┌──────────────────┐
│  AI Agent        │ ◄────────────────────────► │  MCP Server       │
│  (opencode,      │                            │  (google-docs-mcp)│
│   Claude, etc.)  │                            │                    │
└─────────────────┘                            └────────┬─────────┘
                                                        │
                                               Google Docs API
                                               Google Drive API
                                                        │
                                               ┌────────▼─────────┐
                                               │  Google Cloud     │
                                               │  (your account)   │
                                               └──────────────────┘
```

1. Your AI agent launches the MCP server as a **child process** on your machine
2. Communication happens over **stdin/stdout** using JSON-RPC (the MCP protocol)
3. The server authenticates with Google using a **service account** (JSON key file)
4. The server calls the **Google Docs API** and **Google Drive API** on your behalf
5. Results are returned to the agent as structured text

The server is stateless — it authenticates on every request using the service account credentials.

---

## Google Cloud Setup (API Keys)

You need a **Google Cloud service account** with access to the Docs and Drive APIs. This is the "key" that lets the MCP server read/write your documents.

### Step 1: Create a Google Cloud Project

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Click the project dropdown at the top → **New Project**
3. Name it (e.g., `mcp-google-docs`) and click **Create**
4. Make sure the new project is selected in the top dropdown

### Step 2: Enable the APIs

1. In the sidebar, go to **APIs & Services** → **Library**
2. Search for **Google Docs API** → click it → click **Enable**
3. Search for **Google Sheets API** → click it → click **Enable**
4. Search for **Google Drive API** → click it → click **Enable**

### Step 3: Create a Service Account

1. Go to **APIs & Services** → **Credentials**
2. Click **+ Create Credentials** → **Service Account**
3. Fill in:
   - **Service account name**: `mcp-docs-server` (or any name)
   - **Description**: `MCP server for Google Docs access`
4. Click **Create and Continue**
5. (Optional) Grant a role — **Owner** or **Editor** is fine for personal use
6. Click **Done**

### Step 4: Create the JSON Key File

1. Under **Credentials**, click on the service account you just created
2. Go to the **Keys** tab
3. Click **Add Key** → **Create new key**
4. Select **JSON** → click **Create**
5. A JSON file downloads to your computer — this is your credentials file

### Step 5: Secure the Key File

Move it to a secure location and restrict permissions:

```bash
mkdir -p ~/.config/google-docs-mcp
mv ~/Downloads/*.json ~/.config/google-docs-mcp/credentials.json
chmod 600 ~/.config/google-docs-mcp/credentials.json
```

### Step 6: Share Documents with the Service Account

Service accounts are separate Google identities. They can only access documents you explicitly share with them.

1. Open a Google Doc you want the MCP to access
2. Click **Share** (top right)
3. Paste the service account email (found in the JSON key file as `client_email` — looks like `mcp-docs-server@your-project.iam.gserviceaccount.com`)
4. Set permission to **Editor** (for read/write) or **Viewer** (for read-only)
5. Click **Send**

**Tip:** Create a shared Google Drive folder and share the folder — then all docs inside it are automatically accessible.

### Understanding the JSON Key File

The downloaded file looks like this:

```json
{
  "type": "service_account",
  "project_id": "your-project-id",
  "private_key_id": "...",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----\n...",
  "client_email": "mcp-docs-server@your-project.iam.gserviceaccount.com",
  "client_id": "123456789",
  "auth_uri": "https://accounts.google.com/o/oauth2/auth",
  "token_uri": "https://oauth2.googleapis.com/token",
  "auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
  "client_x509_cert_url": "..."
}
```

The important fields:
- `client_email` — this is who you share docs with
- `private_key` — used to sign authentication tokens (keep this secret)

---

## Build the Server

### Prerequisites

- **Go 1.25+** installed ([download](https://go.dev/dl/))

### Build

```bash
cd google-docs-mcp
go build -o google-docs-mcp .
```

This produces a ~25MB binary with no external dependencies at runtime.

### Cross-compile for other platforms

```bash
# Linux (x86_64)
GOOS=linux GOARCH=amd64 go build -o google-docs-mcp-linux .

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o google-docs-mcp-mac .

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o google-docs-mcp-mac-intel .

# Windows
GOOS=windows GOARCH=amd64 go build -o google-docs-mcp.exe .
```

---

## Connect to Agent Harnesses

The same binary works with any MCP-compatible client. The only difference is where you put the config file and the exact JSON format.

### opencode

**Config file:** `opencode.json` in your project root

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

Use in prompts: `list my recent Google Docs use google-docs`

---

### Claude Desktop

**Config file:** `claude_desktop_config.json`

| Platform | Path |
|----------|------|
| macOS | `~/Library/Application Support/Claude/claude_desktop_config.json` |
| Windows | `%APPDATA%\Claude\claude_desktop_config.json` |
| Linux | `~/.config/Claude/claude_desktop_config.json` |

Access via: **Settings** → **Developer** → **Edit Config**

```json
{
  "mcpServers": {
    "google-docs": {
      "command": "/path/to/google-docs-mcp",
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "/path/to/credentials.json"
      }
    }
  }
}
```

Restart Claude Desktop after editing.

---

### Claude Code

**Add via CLI:**

```bash
claude mcp add google-docs \
  --env GOOGLE_APPLICATION_CREDENTIALS=/path/to/credentials.json \
  -- /path/to/google-docs-mcp
```

**Or create `.mcp.json` in your project root:**

```json
{
  "mcpServers": {
    "google-docs": {
      "type": "stdio",
      "command": "/path/to/google-docs-mcp",
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "/path/to/credentials.json"
      }
    }
  }
}
```

**Scopes:**
- `local` (default): private to you, current project only
- `--scope user`: all your projects
- `--scope project`: shared with team (commit `.mcp.json`)

---

### Cursor

**Project-level config:** `.cursor/mcp.json` in your project root

```json
{
  "mcpServers": {
    "google-docs": {
      "command": "/path/to/google-docs-mcp",
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "/path/to/credentials.json"
      }
    }
  }
}
```

**Global config:** `~/.cursor/mcp.json`

Cursor uses `env` for environment variables. You can also use `${env:VARIABLE_NAME}` syntax:
```json
{
  "mcpServers": {
    "google-docs": {
      "command": "/path/to/google-docs-mcp",
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "${env:GOOGLE_APPLICATION_CREDENTIALS}"
      }
    }
  }
}
```

---

### VS Code

**Config file:** `.vscode/mcp.json` in your workspace, or user-level settings

```json
{
  "servers": {
    "google-docs": {
      "type": "stdio",
      "command": "/path/to/google-docs-mcp",
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "/path/to/credentials.json"
      }
    }
  }
}
```

Note: VS Code uses `"servers"` (not `"mcpServers"`).

VS Code supports input variables for sensitive values:
```json
{
  "inputs": [
    {
      "id": "google-creds",
      "type": "promptString",
      "description": "Path to Google credentials JSON"
    }
  ],
  "servers": {
    "google-docs": {
      "type": "stdio",
      "command": "/path/to/google-docs-mcp",
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "${input:google-creds}"
      }
    }
  }
}
```

---

### Windsurf (Cascade)

**Config file:** `~/.codeium/windsurf/mcp_config.json`

```json
{
  "mcpServers": {
    "google-docs": {
      "command": "/path/to/google-docs-mcp",
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "/path/to/credentials.json"
      }
    }
  }
}
```

Note: Windsurf only supports global config (no project-level MCP files). For remote HTTP servers, Windsurf uses `"serverUrl"` instead of `"url"`.

---

### Cline (VS Code Extension)

**Config file:** `~/.cline/mcp_servers.json`

```json
{
  "mcpServers": {
    "google-docs": {
      "command": "/path/to/google-docs-mcp",
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "/path/to/credentials.json"
      }
    }
  }
}
```

---

### Continue

**Config file:** `~/.continue/config.json`

```json
{
  "mcpServers": [
    {
      "name": "google-docs",
      "command": "/path/to/google-docs-mcp",
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "/path/to/credentials.json"
      }
    }
  ]
}
```

Note: Continue uses an **array** (not an object) for `mcpServers`.

---

## Available Tools

### Google Docs Tools

| Tool | Parameters | Description |
|------|-----------|-------------|
| `create_document` | `title` | Create a new Google Doc. Returns the document ID. |
| `read_document` | `document_id` | Read the full text content of a Google Doc. |
| `write_document` | `document_id`, `content` | Replace the entire body of a document with new text. |
| `append_document` | `document_id`, `content` | Append text to the end of a document. |
| `search_documents` | `query` | Full-text search across all accessible Google Docs. |
| `list_documents` | `query` (optional), `limit` (optional) | List recent Google Docs. |
| `delete_document` | `document_id` | Move a document to trash. |

### Google Sheets Tools

| Tool | Parameters | Description |
|------|-----------|-------------|
| `create_sheet` | `title` | Create a new Google Sheet. Returns the spreadsheet ID. |
| `read_sheet` | `spreadsheet_id` | Read the content of a Google Sheet (tab-separated values). |
| `write_sheet` | `spreadsheet_id`, `content` | Replace the content of a Google Sheet with tab-separated values. |
| `list_sheets` | `query` (optional), `limit` (optional) | List recent Google Sheets. |
| `delete_sheet` | `spreadsheet_id` | Move a sheet to trash. |

### Example Prompts

```
Create a new Google Doc called "Project Ideas"
Create a new Google Sheet called "Budget 2024"
Read the document with ID 1aBcDeFgHiJkLmNoPqRsTuVwXyZ
Read the sheet with ID 1aBcDeFgHiJkLmNoPqRsTuVwXyZ
Search for documents containing "quarterly budget"
List my 5 most recent Google Docs
List my 3 most recent Google Sheets
Append "Next steps: follow up with team" to document 1aBcDeFgHiJkLmNoPqRsTuVwXyZ
Replace all content in document 1aBcDeFgHiJkLmNoPqRsTuVwXyZ with "Meeting notes from today"
Replace all content in sheet 1aBcDeFgHiJkLmNoPqRsTuVwXyZ with:
  Name	Age	City
  Alice	30	NYC
  Bob	25	LA
Delete document 1aBcDeFgHiJkLmNoPqRsTuVwXyZ
Delete sheet 1aBcDeFgHiJkLmNoPqRsTuVwXyZ
```

---

## Environment Variables

| Variable | Description | Required | Default |
|----------|-------------|----------|---------|
| `GOOGLE_APPLICATION_CREDENTIALS` | Path to the service account JSON key file | No | `credentials.json` in working directory |

---

## Troubleshooting

### "Failed to create Google HTTP client"
- Check that the credentials file exists at the path specified
- Verify the JSON file is valid (not corrupted download)
- Ensure `GOOGLE_APPLICATION_CREDENTIALS` points to the correct file

### "google: could not find default credentials"
- The service account JSON file is missing or the path is wrong
- Try: `export GOOGLE_APPLICATION_CREDENTIALS=/path/to/credentials.json`

### "Permission denied" / "403 Forbidden"
- The document hasn't been shared with the service account email
- Open the Google Doc → Share → add the `client_email` from your JSON key file
- Make sure the APIs are enabled in Google Cloud Console

### "API not enabled"
- Go to Google Cloud Console → APIs & Services → Library
- Enable both **Google Docs API** and **Google Drive API**

### Server doesn't appear in the agent
- Check the config file syntax (no trailing commas, valid JSON)
- Verify the binary path is absolute (e.g., `/home/user/google-docs-mcp`, not `./google-docs-mcp`)
- Restart the agent after editing config
- Test the server manually: `echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | GOOGLE_APPLICATION_CREDENTIALS=/path/to/credentials.json /path/to/google-docs-mcp`

### Build fails with "network unreachable"
- Set `GONOSUMCHECK=* GONOSUMDB=*` environment variable
- Or use a proxy/VPN and retry

---

## Project Structure

```
google-docs-mcp/
├── main.go              # Entry point, MCP server setup
├── auth.go              # Service account JWT authentication
├── context.go           # Context helper for passing the Google client
├── google.go            # Google Docs & Drive API wrapper
├── tools.go             # MCP tool registrations & handlers
├── types.go             # Input structs with jsonschema tags
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
├── .gitignore           # Ignores binary + credentials
├── opencode.json.example  # opencode config snippet
└── README.md            # This file
```
