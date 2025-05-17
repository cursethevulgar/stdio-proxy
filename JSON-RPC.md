# Raw JSON-RPC commands for MCP

## Initialize

```json
{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "initialize",
    "params": {
        "protocolVersion": "2025-03-26",
        "capabilities": {
            "roots": {
                "listChanged": true
            }
        },
        "clientInfo": {
            "name": "Visual Studio Code",
            "version": "1.100.2"
        }
    }
}
```

`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{"roots":{"listChanged":true}},"clientInfo":{"name":"Visual Studio Code","version":"1.100.2"}}}`

## Send notification 

Notification, not a request, identified by the missing `id` field.

Signals to the server that the _initialize_ response has been processed and the client is ready to interact with the MCP server.

```json
{
    "jsonrpc": "2.0",
    "method": "notifications/initialized"
}
```

`{"jsonrpc":"2.0","method":"notifications/initialized"}`

## List tools

```json
{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "tools/list",
    "params": {}
}
```

`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`

## Call tool

Calling tool **list_pull_requests** with arguments **owner:github**, **repo:github-mcp-server** and **state:open**.

```json
{
    "jsonrpc": "2.0",
    "id": 3,
    "method": "tools/call",
    "params": {
        "name": "list_pull_requests",
        "arguments": {
            "owner": "github",
            "repo": "github-mcp-server",
            "state": "open"
        },
        "_meta": {
            "progressToken": "702b4baf-9467-41a9-bb64-6fa72c65e4cf"
        }
    }
}
```

`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_pull_requests","arguments":{"owner":"github","repo":"github-mcp-server","state":"open"},"_meta":{"progressToken":"702b4baf-9467-41a9-bb64-6fa72c65e4cf"}}}`

