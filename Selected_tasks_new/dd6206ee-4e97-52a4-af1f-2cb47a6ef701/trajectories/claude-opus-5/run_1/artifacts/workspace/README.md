# dev-mcp-servers

Ten small MCP servers for everyday development and security checks. Each one is a separate static binary you add to Claude Code, Claude Desktop, Cursor or any other MCP client with one line, and each does one job well: look up vulnerabilities, grade security headers, decode a JWT, test a regex, explain a cron expression, validate JSON against a schema, lint an OpenAPI document or a Dockerfile, read statistics out of a git repository, or build an `llms.txt`.

All servers are Go in one module, speak stdio only, validate every input against a bounded schema, bound their inputs and run time, send no telemetry, and ship with Go test suites that cover every tool.

## Servers

| Server | Purpose | Install |
|---|---|---|
| [osv-advisories](packages/osv-advisories) | Query OSV.dev for known vulnerabilities by package and version; scan `package-lock.json`, `requirements.txt`, `poetry.lock` and `go.sum` | `claude mcp add osv-advisories -- docker run --rm -i ghcr.io/basitalisandhu/mcp-osv-advisories:0.1.0` |
| [security-headers](packages/security-headers) | Fetch a public URL's response headers and grade CSP, HSTS, X-Frame-Options, X-Content-Type-Options, Referrer-Policy, Permissions-Policy and cookies | `claude mcp add security-headers -- docker run --rm -i ghcr.io/basitalisandhu/mcp-security-headers:0.1.0` |
| [jwt-tools](packages/jwt-tools) | Decode a JWT without verifying it, flag `alg: none`, expiry and missing claims, verify HS256/RS256 with a key, sign test tokens | `claude mcp add jwt-tools -- docker run --rm -i ghcr.io/basitalisandhu/mcp-jwt-tools:0.1.0` |
| [regex-lab](packages/regex-lab) | Test a regex against samples under a timeout, explain it, detect catastrophic backtracking | `claude mcp add regex-lab -- docker run --rm -i ghcr.io/basitalisandhu/mcp-regex-lab:0.1.0` |
| [cron-tools](packages/cron-tools) | Parse, explain and validate 5-field cron, list the next runs in a time zone | `claude mcp add cron-tools -- docker run --rm -i ghcr.io/basitalisandhu/mcp-cron-tools:0.1.0` |
| [json-schema-tools](packages/json-schema-tools) | Validate JSON against drafts 07, 2019-09 and 2020-12, infer a schema from samples, diff two schemas with a compatibility verdict | `claude mcp add json-schema-tools -- docker run --rm -i ghcr.io/basitalisandhu/mcp-json-schema-tools:0.1.0` |
| [openapi-lint](packages/openapi-lint) | Lint OpenAPI 3.x for missing security, responses, descriptions and versioning; list operations | `claude mcp add openapi-lint -- docker run --rm -i ghcr.io/basitalisandhu/mcp-openapi-lint:0.1.0` |
| [dockerfile-lint](packages/dockerfile-lint) | Lint Dockerfiles for root users, `latest` tags, secrets in `ENV`/`ARG`, missing `HEALTHCHECK`, apt without cleanup, `ADD` vs `COPY` | `claude mcp add dockerfile-lint -- docker run --rm -i ghcr.io/basitalisandhu/mcp-dockerfile-lint:0.1.0` |
| [git-insights](packages/git-insights) | Read-only git statistics: log, blame ownership, churn, authors, large files | `claude mcp add git-insights -- docker run --rm -i ghcr.io/basitalisandhu/mcp-git-insights:0.1.0` |
| [llms-txt](packages/llms-txt) | Generate `llms.txt` from local Markdown or a sitemap, check an existing one | `claude mcp add llms-txt -- docker run --rm -i ghcr.io/basitalisandhu/mcp-llms-txt:0.1.0` |

Every package README lists its tools with inputs and outputs, the exact `claude mcp add` command, a `.mcp.json` snippet, and what the server touches on disk and on the network.

## Quick start

From a checkout, build the server you want and add it:

```bash
git clone https://github.com/basitalisandhu/dev-mcp-servers
cd dev-mcp-servers
go build -o mcp-jwt-tools ./packages/jwt-tools/cmd/mcp-jwt-tools
claude mcp add jwt-tools -- "$PWD/mcp-jwt-tools"
claude mcp list
```

Add `-s user` to install for every project rather than the current one. For clients that read `.mcp.json` (Claude Code, Claude Desktop, Cursor), add an entry per server:

```json
{
  "mcpServers": {
    "jwt-tools": { "command": "docker", "args": ["run", "--rm", "-i", "ghcr.io/basitalisandhu/mcp-jwt-tools:0.1.0"] },
    "osv-advisories": { "command": "docker", "args": ["run", "--rm", "-i", "ghcr.io/basitalisandhu/mcp-osv-advisories:0.1.0"] }
  }
}
```

Pin the image version, as above. An unpinned `:latest` runs whatever was pushed to the registry most recently, which turns an image update into code that runs inside your editor without review.

Images and release archives are published when a version tag is pushed; until a tag exists for a version, build from a checkout.

## Install

Every release is published by `publish-github-packages.yml` as a container image per server on the GitHub Container Registry, and by `release.yml` as an archive per platform on the GitHub release.

| Server | Container (GHCR) | Archive asset |
|---|---|---|
| osv-advisories | `docker run --rm -i ghcr.io/basitalisandhu/mcp-osv-advisories:0.1.0` | `mcp-osv-advisories_0.1.0_<os>_<arch>.tar.gz` |
| security-headers | `docker run --rm -i ghcr.io/basitalisandhu/mcp-security-headers:0.1.0` | `mcp-security-headers_0.1.0_<os>_<arch>.tar.gz` |
| jwt-tools | `docker run --rm -i ghcr.io/basitalisandhu/mcp-jwt-tools:0.1.0` | `mcp-jwt-tools_0.1.0_<os>_<arch>.tar.gz` |
| regex-lab | `docker run --rm -i ghcr.io/basitalisandhu/mcp-regex-lab:0.1.0` | `mcp-regex-lab_0.1.0_<os>_<arch>.tar.gz` |
| cron-tools | `docker run --rm -i ghcr.io/basitalisandhu/mcp-cron-tools:0.1.0` | `mcp-cron-tools_0.1.0_<os>_<arch>.tar.gz` |
| json-schema-tools | `docker run --rm -i ghcr.io/basitalisandhu/mcp-json-schema-tools:0.1.0` | `mcp-json-schema-tools_0.1.0_<os>_<arch>.tar.gz` |
| openapi-lint | `docker run --rm -i ghcr.io/basitalisandhu/mcp-openapi-lint:0.1.0` | `mcp-openapi-lint_0.1.0_<os>_<arch>.tar.gz` |
| dockerfile-lint | `docker run --rm -i ghcr.io/basitalisandhu/mcp-dockerfile-lint:0.1.0` | `mcp-dockerfile-lint_0.1.0_<os>_<arch>.tar.gz` |
| git-insights | `docker run --rm -i ghcr.io/basitalisandhu/mcp-git-insights:0.1.0` | `mcp-git-insights_0.1.0_<os>_<arch>.tar.gz` |
| llms-txt | `docker run --rm -i ghcr.io/basitalisandhu/mcp-llms-txt:0.1.0` | `mcp-llms-txt_0.1.0_<os>_<arch>.tar.gz` |

### Binaries from a release

Each release carries `linux` and `darwin` archives for `amd64` and `arm64`, plus `checksums.txt` with a SHA-256 for every archive. Download the archive for your platform, check it with `sha256sum -c checksums.txt`, unpack it and put the `mcp-<server>` binary on your `PATH`. Every binary speaks MCP on stdio.

### Container images

Images are built for `linux/amd64` and `linux/arm64`, run as an unprivileged user, and speak stdio, so `-i` is required and no port is published. Each image is tagged with the version and `latest`; pin the version.

With Claude Code:

```bash
claude mcp add jwt-tools -- docker run --rm -i ghcr.io/basitalisandhu/mcp-jwt-tools:0.1.0
```

With Cursor (`.cursor/mcp.json`) or any client that reads `.mcp.json`:

```json
{
  "mcpServers": {
    "jwt-tools": {
      "command": "docker",
      "args": ["run", "--rm", "-i", "ghcr.io/basitalisandhu/mcp-jwt-tools:0.1.0"]
    }
  }
}
```

A container only sees the files you mount. For servers that read local files (`dockerfile-lint`, `openapi-lint`, `osv-advisories` lockfile scans, `llms-txt`), mount the directory read-only and pass paths inside it, for example `docker run --rm -i -v "$PWD:/work:ro" ghcr.io/basitalisandhu/mcp-openapi-lint:0.1.0` and then `/work/openapi.yaml`. For `git-insights`, mount the repository at `/repo` (the image marks only `/repo` as a safe git directory): `docker run --rm -i -v "$PWD:/repo:ro" ghcr.io/basitalisandhu/mcp-git-insights:0.1.0`.

Every image is signed with cosign (keyless) and carries a build provenance attestation; an SPDX SBOM per image is attached to the GitHub release. To check an image before running it:

```bash
cosign verify ghcr.io/basitalisandhu/mcp-jwt-tools:0.1.0 \
  --certificate-identity-regexp '^https://github.com/basitalisandhu/dev-mcp-servers/\.github/workflows/publish-github-packages\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
gh attestation verify oci://ghcr.io/basitalisandhu/mcp-jwt-tools:0.1.0 --owner basitalisandhu
```

To build an image locally from a checkout: `docker build --build-arg SERVER=jwt-tools -t mcp-jwt-tools .`

## Security posture

- **Stdio only.** No server opens a port. Each one is a child process of your MCP client and exits with it.
- **Validated, bounded inputs.** Every tool argument has a schema with length and range limits; files are read with size caps; regex runs, HTTP requests and git commands have timeouts; results are capped.
- **Network only where the job is network, and only to the documented host.** `osv-advisories` talks to `api.osv.dev` and refuses any other origin. `security-headers` fetches the URL you give it, refuses private, loopback, link-local and cloud-metadata addresses (including names that resolve to them), limits redirects and never reads a body. The other eight servers make no network requests at all.
- **Read-only.** No server writes files, runs a shell, or modifies a repository. `git-insights` spawns `git` without a shell from fixed argument lists with validated paths and revisions and `GIT_OPTIONAL_LOCKS=0`; the output of `llms-txt` is returned as text for you to save.
- **No telemetry.** Nothing phones home. There are no analytics, update checks or crash reporters.
- **Honest tool descriptions.** Tool descriptions say what the tool does and returns. They contain no instructions aimed at the model, and the outputs of `decode_jwt` and the lints say when something is unverified or heuristic.
- **Small dependency tree.** One module with one dependency, `gopkg.in/yaml.v3`, used by openapi-lint. Everything else is the Go standard library, and `go.sum` pins what a build uses.
- **Provenance.** Container images get a build provenance attestation and a keyless cosign signature from the workflow run that built them, plus an SPDX SBOM on the release. Release archives carry a SHA-256 checksum file from the same run.

Before adding any MCP server, including these, read its source: it runs with your user's permissions and its tool results go into the model's context. See [SECURITY.md](SECURITY.md) for how to report a problem.

## Repository layout

```
go.mod                          one module: github.com/basitalisandhu/dev-mcp-servers
packages/<name>/
  cmd/mcp-<name>/main.go        the executable: serves the server on stdio
  server.go                     NewServer(): tool registrations and handlers
  *.go                          the logic, importable and tested on its own
  *_test.go                     the suite, driving the server over stdio
  server.json                   MCP registry metadata (checked against the schema in CI)
  README.md                     tools, install, what it touches
internal/mcp                    the stdio JSON-RPC server and the argument schemas
internal/jsval                  JSON values with the key order and number formatting of the originals
internal/jsonschema             JSON Schema validation for json-schema-tools and the checker
internal/mcptest                the test harness: in-process, or MCP_SERVER_BIN over stdio
scripts/check-server-json       offline validation of every server.json
scripts/server.schema.json      the vendored MCP registry schema
.github/workflows/ci.yml        vet, test and check every server.json
.github/workflows/publish-github-packages.yml   GHCR images on a version tag
.github/workflows/release.yml   release archives and checksums on a version tag
Dockerfile                      one image per server: --build-arg SERVER=<name>
```

Build and test everything:

```bash
go build ./...
go vet ./...
go test ./...
go run ./scripts/check-server-json
```

Tests run offline: network-facing servers are tested against an injected fake fetch, and git-insights builds a temporary repository. A suite can also drive a built executable: `MCP_SERVER_BIN=$PWD/mcp-jwt-tools go test ./packages/jwt-tools/...`.

## Adding a server

1. Copy the closest existing package to `packages/<name>` and rename it: the executable lives in `packages/<name>/cmd/mcp-<name>`, and `server.json` repeats the name `io.github.basitalisandhu/<name>`, the version, the `ghcr.io/basitalisandhu/mcp-<name>:<version>` identifier and the `packages/<name>` subfolder.
2. Keep the pattern: `NewServer()` returns an `*mcp.Server`; `main()` serves it on stdio; every tool has bounded `Params`, `Annotations`, and a description that states what it does, what it returns and what it refuses.
3. Keep the logic in separate files so it can be tested without MCP, and write `*_test.go` cases that connect with `mcptest.Connect` and call every tool at least once, including an invalid input.
4. No network unless the tool's purpose is network, and then: one documented host, an allowlist check before the request, a timeout, a response size cap, and an injected fake fetch in tests.
5. Add a row to the table above, a section in `CHANGELOG.md`, and run `go run ./scripts/check-server-json`. CI picks up new packages automatically.

## Releasing

Set every `server.json` version (they move together), add the release to `CHANGELOG.md`, and push an annotated tag:

```bash
git tag -a v0.1.0 -m "0.1.0" && git push origin v0.1.0
```

`publish-github-packages.yml` vets, tests and checks the metadata, then:

- builds and pushes `ghcr.io/basitalisandhu/mcp-<server>:<version>` and `:latest` for every server, generates an SPDX SBOM, records a build provenance attestation and signs the image digest with cosign;
- creates the GitHub release for the tag with generated notes and the SBOMs attached.

`release.yml` builds every server for linux and darwin on amd64 and arm64, packs each binary with its README and the licence into a `.tar.gz`, writes `checksums.txt` with a SHA-256 per archive, and attaches all of it to the release for the tag. No secret is needed for either workflow.

To list the servers in the [MCP registry](https://github.com/modelcontextprotocol/registry), each `server.json` is already in the registry's format; publish with the registry's `mcp-publisher` CLI from the package directory after the images are pushed.

## Related

More tools by the same author: https://github.com/basitalisandhu

- [agent-security-skills](https://github.com/basitalisandhu/agent-security-skills): Claude Code plugin and skill pack for securing LLM agents, including an MCP server over the AI agent incident dataset.

## Licence

MIT. See [LICENSE](LICENSE).
