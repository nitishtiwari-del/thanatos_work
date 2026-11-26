# Repository notes

Ten MCP stdio servers in one Go module, `github.com/basitalisandhu/dev-mcp-servers`. One
executable per server in `packages/<name>/cmd/mcp-<name>`; the logic and the tests live in
`packages/<name>`.

## Layout and conventions

- `internal/mcp` is the stdio JSON-RPC server: `Server`, `Tool`, `Param` (the bounded
  argument schemas) and `Args`. Tools return `mcp.Result`; `mcp.JSONResult` renders a value
  with one-space indentation, which is the shape clients expect from these servers.
- `internal/jsval` is the JSON value model. Objects keep insertion order with array-index
  keys first, and numbers are formatted the way JavaScript formats them, so tool output keeps
  the key, array and number shape of the first release. `jsval.Parse` reports syntax errors
  with the wording V8 uses, because several tools pass those messages through.
- `internal/jsonschema` validates draft-07, 2019-09 and 2020-12 with the error objects
  (instance path, schema path, keyword, message, params) and the keyword order the earlier
  Ajv-based implementation produced. `json-schema-tools` and `scripts/check-server-json`
  both use it.
- `internal/nodefs` wraps file access so failures read like `ENOENT: no such file or
  directory, stat '/x'`, which the tools include in their error text.
- `internal/mcptest` is the test harness. `mcptest.Connect` serves in process over a pipe,
  or spawns `MCP_SERVER_BIN` when that is set, so every case exercises the real protocol.
  `mcptest.RequireInProcess` skips the cases that inject a fake fetch or resolver.
- `packages/regex-lab` carries its own backtracking engine with JavaScript semantics
  (`engine.go`), because the tools report V8 match offsets, named groups and replacement
  behaviour, and the ReDoS probe needs the blow-up a backtracking engine produces.

## Working on it

```bash
go build ./... && go vet ./... && go test ./...
go run ./scripts/check-server-json      # must match scripts/server.schema.json
gofmt -l .                              # must print nothing
```

Run one suite against a built executable with
`MCP_SERVER_BIN=$PWD/mcp-<name> go test ./packages/<name>/...`.

## Things worth knowing

- Test names are the upstream case titles: `Test` plus the title split at
  non-alphanumerics, each part capitalised. Keep that when adding cases.
- Tool output is a contract: key order, array order, `isError`, and the exact error text
  matter. Add a field at the end of the object literal it belongs to, not in the middle.
- `packages/openapi-lint/test/fixtures/petstore.yaml` is the lint fixture; it is read by the
  ported suite and must stay as it is.
- The servers are offline except `osv-advisories` (api.osv.dev only) and `security-headers`
  (the URL the caller passes, with private addresses refused). Tests inject the transport.
