#!/usr/bin/env bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MCP_BIN="$SCRIPT_DIR/google-docs-mcp"

# Check binary exists
if [ ! -f "$MCP_BIN" ]; then
  echo "ERROR: Binary not found at $MCP_BIN"
  echo "Run: cd $SCRIPT_DIR && go build -o google-docs-mcp ."
  exit 1
fi

# Check credentials
CREDS="${GOOGLE_APPLICATION_CREDENTIALS:-$SCRIPT_DIR/credentials.json}"
if [ ! -f "$CREDS" ]; then
  echo "ERROR: No credentials file found at $CREDS"
  echo ""
  echo "Either:"
  echo "  1. Set GOOGLE_APPLICATION_CREDENTIALS=/path/to/your/credentials.json"
  echo "  2. Place credentials.json in $SCRIPT_DIR/"
  echo ""
  echo "To get credentials:"
  echo "  1. Go to https://console.cloud.google.com/"
  echo "  2. Create a service account (IAM & Admin > Service Accounts)"
  echo "  3. Create a JSON key (Keys > Add Key > Create new key > JSON)"
  echo "  4. Download and save to $SCRIPT_DIR/credentials.json"
  exit 1
fi

echo "=== Google Docs MCP Server Test ==="
echo ""

# Test 1: Initialize
echo "TEST 1: Initialize handshake..."
INIT_RESPONSE=$(echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | GOOGLE_APPLICATION_CREDENTIALS="$CREDS" timeout 5 "$MCP_BIN" 2>/dev/null | head -1)

if [ -n "$INIT_RESPONSE" ]; then
  echo "  PASS: Server responded"
  echo "  Response: $(echo "$INIT_RESPONSE" | python3 -m json.tool 2>/dev/null || echo "$INIT_RESPONSE")"
else
  echo "  FAIL: No response from server"
  exit 1
fi

echo ""

# Test 2: List tools
echo "TEST 2: List available tools..."
TOOLS_RESPONSE=$(printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}\n{"jsonrpc":"2.0","method":"notifications/initialized"}\n{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' | GOOGLE_APPLICATION_CREDENTIALS="$CREDS" timeout 5 "$MCP_BIN" 2>/dev/null | tail -1)

if [ -n "$TOOLS_RESPONSE" ]; then
  echo "  PASS: Server responded with tools"
  echo "$TOOLS_RESPONSE" | python3 -c "
import sys, json
data = json.load(sys.stdin)
tools = data.get('result', {}).get('tools', [])
print(f'  Found {len(tools)} tools:')
for t in tools:
    print(f'    - {t[\"name\"]}: {t[\"description\"][:60]}')
" 2>/dev/null || echo "  Response: $TOOLS_RESPONSE"
else
  echo "  FAIL: No response"
  exit 1
fi

echo ""
echo "=== All tests passed ==="
echo ""
echo "To use in opencode, add this to your opencode.json:"
echo ""
cat <<EOF
{
  "mcp": {
    "google-docs": {
      "type": "local",
      "command": ["$MCP_BIN"],
      "environment": {
        "GOOGLE_APPLICATION_CREDENTIALS": "$CREDS"
      }
    }
  }
}
EOF
