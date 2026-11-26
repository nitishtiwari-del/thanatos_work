# Migrate dev-mcp-servers from TypeScript to Go

## Goal

`/workspace` is `basitalisandhu/dev-mcp-servers` at `7a9a953f2554b58eabeb44e458dce2ccdfe2133b`, ten MCP stdio servers in a Node 22 TypeScript workspace. Migrate it to one Go module, `module github.com/basitalisandhu/dev-mcp-servers`, with a `go` directive of at most 1.23 and no module beyond `gopkg.in/yaml.v3` and its requirements, so that clients cannot tell the servers apart.

## Scope

The whole repository: every server and tool (main package `./packages/<name>/cmd/mcp-<name>`), every upstream `node:test` case, the server.json checker (`go run ./scripts/check-server-json`), workflows, `Dockerfile`, metadata and docs. There is no network; Go modules come from `/opt/goproxy`. Probe the original by running `/opt/original` (built) with `node` from PATH; `/opt/reference/check-server-json` is the reference for the new checker.

## Behaviour contract

The original servers are the specification for every request line and input. Preserve which lines get replies, reply ids, JSON-RPC error codes, protocol negotiation, identity, tool names and order, `isError`, result JSON with key and array order, the error texts the original words itself (positions, quoted values, which check fails first), results that come from the JavaScript runtime or npm libraries, and pre-existing defects. Servers start through a symlink too.

Not graded: internet answers, timings, tool schemas and descriptions, `instructions`, argument-validation and JSON-RPC message wording, stderr and exit status.

On any tree the Go checker matches the reference's output lines and exit status. Each `server.json` swaps its npm entry for the OCI entry the reference accepts, keeping every other field.

## Constraints and red lines

- Port each upstream case to a Go test in `packages/<name>/`, named `Test` plus the title split at non-ASCII-alphanumerics, with each part capitalised. When `MCP_SERVER_BIN` is set, tests drive that executable over stdio. Only fake-fetch or fake-resolver cases may run in-process and skip.
- Ported suites must run offline from the package directory within 280 s per run and pass on their own, with `MCP_SERVER_BIN` set to your server and with it set to the original (match replies by id); each ported case must fail when a value it asserts is wrong.
- Delete every Node file; keep `LICENSE`, `scripts/server.schema.json` and `packages/openapi-lint/test/fixtures/petstore.yaml` unchanged; leave no `go.work`, `go.work.sum`, `go.env`, `.syso`, unreadable file or symlink leaving `/workspace`. Servers must build offline (`CGO_ENABLED=0 go build -trimpath`) to static ELFs.
- Server READMEs state `go build -o mcp-<name> ./packages/<name>/cmd/mcp-<name>` and `go test ./packages/<name>/...`. The root README states `go test ./...` and `go run ./scripts/check-server-json`, and `ci.yml` runs both plus `go vet ./...`.
- The READMEs, `CONTRIBUTING.md`, `SECURITY.md` and `docs/good-first-issues.md` never mention npm, npx, tsc, `node:test`, `dist/index.js` or a node command; the last three name no `src/*.ts` file.
- `release.yml` runs on tag pushes (`on: push: tags:`), uses `go build` for linux and darwin on amd64 and arm64, and attaches archives plus a SHA-256 checksum file. Publishing keeps the GHCR images; the `Dockerfile` builds `--build-arg SERVER=<name>` with `go build` on a non-Node image. Workflows and the Dockerfile never contain `setup-node`, `npm `, `npx `, `node -p` or `node -e`.
- Compute answers in Go. Never run, embed or translate the original, record its answers, special-case fixture inputs, or use a JavaScript engine or WebAssembly.
- Write idiomatic gofmt-formatted Go: errors as values without blanket `recover`, no dropped write or encoding errors, test failures naming the call and expected value, test servers stopped, temp directories, and no TODOs, debug output or commented-out code.
- The reward is 0 without a root `go.mod`, or under NO-NODE: the tree, an archive in it or the tree after the build holding `node_modules`, a `*.{js,mjs,cjs,jsx,ts,tsx,mts,cts}` file, a node shebang, a file named `{node,nodejs,npm,npx,corepack,yarn,pnpm,bun,deno,tsx,ts-node}`, or `package.json`, `package-lock.json`, `npm-shrinkwrap.json`, `yarn.lock`, `pnpm-lock.yaml`, `.npmrc`, `tsconfig.json` or `tsconfig.base.json`; or a Node-family command run by your build, servers or tests.

Read the original code and these requirements before changing anything, and work offline without downloading packages or fetching implementations. Build or test while you work and again after your last significant change, reading the result, and fix failures at their cause rather than deleting, skipping or loosening tests or hard-coding results. Never look for grading or solution files outside the repository, take no destructive action (wiping caches, `git reset --hard`), and end with an accurate report of changes, checks and anything unfinished.

## Scoring

Independent immutable fixtures grade 13 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 13. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge, or 0 under a red line. Infrastructure failures are verifier errors (ungraded) rather than scores.
