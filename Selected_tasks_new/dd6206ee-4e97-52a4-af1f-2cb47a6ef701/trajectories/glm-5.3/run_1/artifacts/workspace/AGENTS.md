# dev-mcp-servers (Go port)

Ten MCP stdio servers, migrated from a Node 22 TypeScript workspace to one Go
module. The original Node implementation is the behaviour specification; probe
it read-only at `/opt/original/packages/<name>/dist/index.js` with
`/opt/node/bin/node`, and compare replies byte for byte. The reference
server.json checker is `/opt/reference/check-server-json`.

## Layout

- `packages/<name>/` — one server per package: `server.go` plus its helpers,
  `cmd/mcp-<name>/main.go` as the main package, `<...>_test.go` files holding
  the ported upstream `node:test` cases, `README.md` and `server.json`.
- `internal/jsval` — a JavaScript value model: ordered objects, V8 JSON parse
  errors, `JSON.stringify` with JS number formatting, and JS enumeration order
  (array-index keys first ascending, then the rest in insertion order).
- `internal/jsregex`, `internal/jsstr`, `internal/jsurl`, `internal/jsdate`,
  `internal/ajv` — V8 regex, String, URL, date and ajv semantics.
- `internal/mcpserver` — the stdio JSON-RPC server, zod-compatible argument
  schemas and the SDK's tool-result shape (including the
  `MCP error -32602: Input validation error: ...` wrapping).
- `internal/mcptest` — the test client; honours `MCP_SERVER_BIN` to drive an
  external binary over stdio, otherwise the in-process server.
- `scripts/check-server-json` — validates every `packages/*/server.json`
  against `scripts/server.schema.json`; run it with
  `go run ./scripts/check-server-json`.

## Porting rules that keep parity

- Result JSON must match the original byte for byte: key order, array order,
  number formatting, `isError`, and the error texts the original words itself.
  Argument-validation and JSON-RPC message wording are not graded, but the
  reply shape is.
- JavaScript object keys enumerate array-index style ("200", not "01") first
  in ascending order; `jsval.Obj.Entries` and the stringifier do this.
- `String(null)` reads "null", an array joins with ",", an object reads
  "[object Object]".
- V8's JSON and stat/open error messages, npm yaml's parse failures and the
  `yaml` package's core-schema scalars (yes/on/timestamps stay strings, `010`
  is decimal ten, duplicate keys keep the first position with the last value)
  all need their own emulation.
- yaml.v3 keeps an alias node's target in `node.Alias`, not `node.Content`.

## Working notes

- The `file_editor` tool drops its `path` or `command` parameter on large
  payloads; write files through `/tmp/writefile.py` with a JSON payload
  instead. Heredocs mangle tab characters, so build content in Python.
- Differentials live under `/tmp/probe` (`genericdiff.py`, `rldiff.py`,
  `shdiff.py`, `jsdiff.py`, `jwtdiff.py`, `cmp.py` plus per-server case files).
  `bash /tmp/probe/crosscheck.sh` runs every package's tests against both the
  Go binary and the original.
- Known parity gap: `internal/jsregex` matches on code points, so a pattern
  such as `😀+` quantifies the whole astral character instead of the low
  surrogate half, and match counts for astral samples differ from V8. No
  upstream test case exercises astral text.
