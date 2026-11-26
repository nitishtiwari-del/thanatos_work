# dockerfile-lint MCP server

Parses Dockerfiles (comments, `escape` directive, line continuations, heredocs, multi-stage builds) and lints them for the mistakes that matter in production images. Static analysis only; Docker is never invoked.

Part of [dev-mcp-servers](https://github.com/basitalisandhu/dev-mcp-servers). Stdio transport only; the server never opens a port.

## Tools

| Tool | Input | What it returns |
|---|---|---|
| `lint_dockerfile` | `path` or `content`, `ignore?` | Findings with rule id, severity, line and fix: final stage running as root, `latest` or missing tags, no digest, credential-like `ENV`/`ARG` names and literals, missing `HEALTHCHECK`, `apt-get` without cleanup or `--no-install-recommends`, `apt-get upgrade`, `apk add` without `--no-cache`, `pip` without `--no-cache-dir`, `ADD` for plain files or URLs, `curl | sh`, `sudo`, relative `WORKDIR`, repeated `CMD`/`ENTRYPOINT`, shell-form `CMD`, `EXPOSE 22`, `MAINTAINER`, `COPY . .`, `COPY` after `USER` without `--chown`. |
| `parse_dockerfile` | `path` or `content` | Instructions with line ranges and stage index, stages with `AS` names and base images, escape character. |
| `explain_rule` | `rule` | Severity, description and fix for one rule. |

## Install

The published image runs on stdio and opens no port:

```bash
docker pull ghcr.io/basitalisandhu/mcp-dockerfile-lint:0.1.0
```

Any client that reads `.mcp.json` (Claude Code, Claude Desktop, Cursor):

```json
{
  "mcpServers": {
    "dockerfile-lint": {
      "command": "docker",
      "args": ["run", "--rm", "-i", "ghcr.io/basitalisandhu/mcp-dockerfile-lint:0.1.0"]
    }
  }
}
```

Pin the version as shown so that an update cannot change what runs in your editor without you noticing. From a checkout, build the binary and point the client at it:

```bash
go build -o mcp-dockerfile-lint ./packages/dockerfile-lint/cmd/mcp-dockerfile-lint
```

## What it touches

- Network: None.
- Local files: Reads the one file you name, up to 1 MB.
- Telemetry: none.

## Notes

- `FROM $ARG` bases are checked against the declared `ARG`s; `scratch` and stage references are exempt from tag checks.
- Rules are heuristics on the text; a clean result does not scan the image's packages.

## Build and test

```bash
go build -o mcp-dockerfile-lint ./packages/dockerfile-lint/cmd/mcp-dockerfile-lint
go test ./packages/dockerfile-lint/...
```

The tests drive the server over stdio and never reach the network. Set `MCP_SERVER_BIN` to run them against a built executable.

## Licence

MIT. See [LICENSE](../../LICENSE).
