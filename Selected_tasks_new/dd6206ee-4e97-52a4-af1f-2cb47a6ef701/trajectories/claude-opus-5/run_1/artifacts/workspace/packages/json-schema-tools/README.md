# json-schema-tools MCP server

Validates JSON against JSON Schema drafts 07, 2019-09 and 2020-12, infers a schema from sample documents, and diffs two schemas with a compatibility verdict per change.

Part of [dev-mcp-servers](https://github.com/basitalisandhu/dev-mcp-servers). Stdio transport only; the server never opens a port.

## Tools

| Tool | Input | What it returns |
|---|---|---|
| `validate_json` | `schema`, `data`, `draft?` | `valid`, draft used, error count and up to 200 errors with JSON Pointer path, schema path, keyword, message and params. Formats (email, uri, date-time, uuid and more) are checked. |
| `infer_schema` | `samples` (array of documents or a JSON string), `enum_threshold?`, `detect_formats?`, `title?` | A draft 2020-12 schema: types unioned across samples, `required` for keys present in every sample, nested objects, array items, string formats, optional enums. |
| `diff_schemas` | `before`, `after` | Every change with path, before and after values and an impact: breaking, compatible or review, from the point of view of documents valid under `before`. |

## Install

The published image runs on stdio and opens no port:

```bash
docker pull ghcr.io/basitalisandhu/mcp-json-schema-tools:0.1.0
```

Any client that reads `.mcp.json` (Claude Code, Claude Desktop, Cursor):

```json
{
  "mcpServers": {
    "json-schema-tools": {
      "command": "docker",
      "args": ["run", "--rm", "-i", "ghcr.io/basitalisandhu/mcp-json-schema-tools:0.1.0"]
    }
  }
}
```

Pin the version as shown so that an update cannot change what runs in your editor without you noticing. From a checkout, build the binary and point the client at it:

```bash
go build -o mcp-json-schema-tools ./packages/json-schema-tools/cmd/mcp-json-schema-tools
```

## What it touches

- Network: None. Remote `$ref` targets are not fetched.
- Local files: None.
- Telemetry: none.

## Notes

- Ajv runs with `strict: false` so real-world schemas with unknown keywords still validate.
- Draft-04 and draft-06 schemas are rejected; update `$schema` or remove it.
- Schemas and documents can be passed as JSON values or as JSON strings; both are capped at 2 MB.

## Build and test

```bash
go build -o mcp-json-schema-tools ./packages/json-schema-tools/cmd/mcp-json-schema-tools
go test ./packages/json-schema-tools/...
```

The tests drive the server over stdio and never reach the network. Set `MCP_SERVER_BIN` to run them against a built executable.

## Licence

MIT. See [LICENSE](../../LICENSE).
