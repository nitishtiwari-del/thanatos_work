# truth.md - dev-mcp-servers, TypeScript monorepo to one Go module

## Provenance

This is the private golden-trajectory projection for bundle `dd6206ee-4e97-52a4-af1f-2cb47a6ef701`, the migration of `basitalisandhu/dev-mcp-servers` (MIT, `LICENSE` kept byte for byte) from ten Node 22 TypeScript MCP stdio servers in one npm workspace to one Go module, from base commit `7a9a953f2554b58eabeb44e458dce2ccdfe2133b` (tree `47adb20f5258178114ca36773d5d5bd1e298c1e8`) to reference commit `ec6bc4906d511c508aa674b5bc98a8b764d2c984`, under evaluation version `stg-10-openapi-lint-ts-to-go-rewardkit-2026-10-19`. It is derived from frozen bundle bytes alone: `instruction.md`, `task.toml`, `environment/Dockerfile`, `tests/Dockerfile`, `tests/test.sh`, `tests/test_outputs.py`, `tests/config.json`, `tests/judge.toml`, `tests/reward.toml` and `solution/fix.patch` (Harbor 0.24.0 / harbor-rewardkit 0.2.3 layout). It records the reference route through the task and the checker identifier each step discharges. The reference commit `ec6bc4906d511c508aa674b5bc98a8b764d2c984` is `base_commit` plus `solution/fix.patch` as one commit whose only parent is `base_commit` (author and committer Priyanshu Shroti <priyanshu.shroti@ethara.ai>, dated 2026-10-23T12:00:00+05:30, message "Migrated from TypeScript to Go"), published on the Zahgon fork as the head of `main` of `https://github.com/Zahgon/dev-mcp-servers`, where it supersedes the earlier migration commit, which had not been published.

`solution/fix.patch` is the git diff from the base commit to the gold tree, and `solution/solve.sh` applies it to `/workspace`. It touches 246 paths: 146 added, 69 deleted and 31 modified. No public Go rewrite of the repository exists; the reference commit is the gold tree of this bundle and is reproducible: in a clone at the base commit, `git apply --binary solution/fix.patch`, `git add -A`, then `git commit` with `GIT_AUTHOR_NAME=GIT_COMMITTER_NAME="dev-mcp-servers gold"`, `GIT_AUTHOR_EMAIL=GIT_COMMITTER_EMAIL=gold@dev-mcp-servers.invalid`, `GIT_AUTHOR_DATE=GIT_COMMITTER_DATE="2026-10-22T00:00:00Z"` and the message `Migrate every server to Go` gives exactly `metadata.reference_commit`.

This file is private. `environment/Dockerfile` never copies `solution/` or `tests/` into the agent image, and the verifier image keeps `/tests` at mode 700, so nothing here reaches the agent under test. No byte of this document may appear on the agent-visible surface, and no value stated here may be restated in `instruction.md`.

The verifier stands in for the original test suite differentially, and no expected value is stored anywhere in the bundle. `tests/Dockerfile` fetches the base commit, checks its tree hash, installs it with `npm ci` from its own `package-lock.json`, builds it with `npm run build` on Node 22.20.0 and keeps the result at `/opt/original` with that Node at `/opt/original-node/bin/node`. Both belong to `root:reference` with no access for others: the original runs only as the unprivileged `reference` user (uid 1001), while the delivered build, servers and tests run as `grader` (uid 1000), which can neither read nor execute it. At grading time the verifier's own native Go suite (`conformance/` in `config['source_files']`, standard library only) sends every hidden case, raw request line and checker tree to the delivered program and to the original and requires equal answers. The delivered Go suites are then run against the original servers and against seeded one-value faults of them.

## Scope boundary

`config['source_provenance'].adaptations` in `tests/config.json` records three deliberate adaptations, and the Behaviour contract of `instruction.md` names the tolerated and ungraded differences. No step below may contradict them.

- The oracle is the original program at grading time. The hidden cases, raw request lines and checker trees were authored for this task. The checker's reference is `scripts/check-server-json.mjs` with its `package.json` and npm checks replaced by the stated OCI and Go layout checks (`conformance/testdata/checker/reference.mjs`, byte-identical to the script that `environment/Dockerfile` installs behind `/opt/reference/check-server-json`).
- Seeded faults are one-value edits of the original servers' compiled `dist/` files, each breaking a value that an upstream `node:test` case asserts. There are 78 faults across the ten servers, in `grader/faults/<server>.json`.
- No key material is stored in the grader. The jwt-tools corpus holds `{{key:...}}`, `{{jws:...}}` and `{{jws-tampered:...}}` markers; at grading time `fill_key_markers()` in `tests/test_outputs.py` has the original's Node (as `reference`) run `grader/keygen.js`, which generates keys of the same kinds, sizes and PEM encodings (RSA 2048/1024/512 PKCS#8, PKCS#1 and SPKI, an AES-128-CBC encrypted PKCS#8 P-256 key and legacy-encrypted PKCS#1 RSA key, P-256 PKCS#8/SEC1/SPKI, Ed25519, X448, RSA-PSS and DSA 1024) and the RS256/RS512 tokens signed with them, so the same requests reach the delivered and the original server. Only public keys and certificates with no stored private key stay literal.
- The instruction's tolerated differences are `elapsed_ms`; `lint_openapi` finding messages and their order within a severity; and runtime, library or git wording after an error text's first `: `, except in json-schema-tools and except that openapi-lint parse errors keep the original's position. The instruction's not-graded list covers internet answers, timings, tool schemas and descriptions, `instructions`, argument-validation and JSON-RPC message wording, and stderr and exit status. All of these apply.
- Internet answers are concretely the advisories `api.osv.dev` returns to `query_package`, `query_batch`, `get_vulnerability` and `scan_lockfile`, and the headers `check_url_headers` fetches. The original pins `OSV_ORIGIN` at line 6 of the deleted `packages/osv-advisories/src/osv.ts`, resolves hosts at line 81 of the deleted `packages/security-headers/src/fetcher.ts` and fetches at its line 113. The sandbox and verifier are offline. The gold ports both clients in full, and the corpora grade every answer they give before a request.
- json-schema-tools schemas with `$async` have no stable original answer, because Ajv returns a Promise. The corpus holds no such schema.
- The workflows and the Dockerfile are checked as text, not run.

How the agent can observe each graded behaviour:

- For the server groups and `mcp_transport`, run `node /opt/original/packages/<name>/dist/index.js` (Node 22.20.0 is on PATH at `/opt/node/bin/node`) and send it the same MCP lines as the Go server. This covers identity, tool names, every tool result and error text, runtime and library behaviour, raw request handling and the symlinked start. The upstream suites run with `node --test /opt/original/packages/<name>/test/`.
- For the ported suites, point the Go tests at the original by setting `MCP_SERVER_BIN` to a script that runs the original server on Node, which is exactly the grader's original run. The seeded faults are one-value changes to values the upstream cases assert, so a port that asserts at least what its upstream case asserts catches them.
- For `server_json_check`, run `/opt/reference/check-server-json` from a repository root (the migrated tree or any edited copy) and compare its stdout, stderr and exit status with `go run ./scripts/check-server-json`.
- For `repository`, every check is a rule stated in the instruction: module line, go directive, module set, removed and kept files, README commands, forbidden strings, workflow and Dockerfile content, readable files and symlinks.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | One Go module at the root: `module github.com/basitalisandhu/dev-mcp-servers`, `go 1.23`, requiring only `gopkg.in/yaml.v3` v3.0.1 | patch adds `go.mod` and `go.sum` (yaml.v3 and its `gopkg.in/check.v1` requirement) | `repository` (static/go_mod, static/modules); precondition of every group |
| D2 | No Node left in the tree, with the registry schema, licence and openapi-lint fixture kept | patch deletes `package.json`, `package-lock.json`, `tsconfig.base.json`, `scripts/check-server-json.mjs` and every server's `src/*.ts`, `test/*.test.mjs`, `package.json` and `tsconfig.json`; it leaves `LICENSE`, `scripts/server.schema.json` and `packages/openapi-lint/test/fixtures/petstore.yaml` untouched | `repository` (static/removed, static/kept, scan/readable, scan/symlinks-inside); NO-NODE red line |
| D3 | Shared JavaScript value model: ordered objects, UTF-16 views of WTF-8 strings, `JSON.parse` and `JSON.stringify`, `Number#toString` | patch adds `internal/jsv/value.go` | `mcp_transport`, `server_json_check`, every server group |
| D4 | MCP stdio layer reproducing the TypeScript SDK's envelopes, negotiation and argument checks | patch adds `internal/mcp/server.go` and `internal/mcp/args.go` | `mcp_transport`; TestIdentity and TestSymlinkStart in every server group |
| D5 | ECMAScript regex engine and an Ajv 8 port with its draft meta-schemas and ajv-formats | patch adds `internal/jsregex/` (`chars.go`, `escape.go`, `match.go`, `parse.go`, `regexp.go`) and `internal/ajv/` (Go sources, `uri_test.go`, `meta/draft-07.json`, `meta/2019-09/*.json`, `meta/2020-12/*.json`) | `json_schema_tools`, `regex_lab`, `server_json_check` |
| D6 | cron-tools in Go with ported tests, Go README and OCI server.json | patch adds `packages/cron-tools/cmd/mcp-cron-tools/` (incl. `zoneinfo.zip`, `icu-extra.zi`), modifies its `README.md` and `server.json`, deletes `src/cron.ts`, `src/index.ts` | `cron_tools`, `mcp_transport` |
| D7 | dockerfile-lint in Go with ported tests, Go README and OCI server.json | patch adds `packages/dockerfile-lint/cmd/mcp-dockerfile-lint/`, modifies its `README.md` and `server.json`, deletes `src/dockerfile.ts`, `src/index.ts` | `dockerfile_lint`, `mcp_transport` |
| D8 | git-insights in Go with ported tests, Go README and OCI server.json | patch adds `packages/git-insights/cmd/mcp-git-insights/`, modifies its `README.md` and `server.json`, deletes `src/git.ts`, `src/index.ts` | `git_insights`, `mcp_transport` |
| D9 | json-schema-tools in Go with ported tests, Go README and OCI server.json | patch adds `packages/json-schema-tools/cmd/mcp-json-schema-tools/`, modifies its `README.md` and `server.json`, deletes `src/index.ts`, `src/schema.ts` | `json_schema_tools`, `mcp_transport` |
| D10 | jwt-tools in Go with ported tests, Go README and OCI server.json | patch adds `packages/jwt-tools/cmd/mcp-jwt-tools/`, modifies its `README.md` and `server.json`, deletes `src/index.ts`, `src/jwt.ts` | `jwt_tools`, `mcp_transport` |
| D11 | llms-txt in Go with ported tests, Go README and OCI server.json | patch adds `packages/llms-txt/cmd/mcp-llms-txt/`, modifies its `README.md` and `server.json`, deletes `src/index.ts`, `src/llms.ts` | `llms_txt`, `mcp_transport` |
| D12 | openapi-lint in Go with ported tests, Go README and OCI server.json | patch adds `packages/openapi-lint/cmd/mcp-openapi-lint/`, modifies its `README.md` and `server.json`, deletes `src/index.ts`, `src/lint.ts` | `openapi_lint`, `mcp_transport` |
| D13 | osv-advisories in Go with ported tests, Go README and OCI server.json | patch adds `packages/osv-advisories/cmd/mcp-osv-advisories/`, modifies its `README.md` and `server.json`, deletes `src/index.ts`, `src/lockfiles.ts`, `src/osv.ts` | `osv_advisories`, `mcp_transport` |
| D14 | regex-lab in Go with ported tests, Go README and OCI server.json | patch adds `packages/regex-lab/cmd/mcp-regex-lab/`, modifies its `README.md` and `server.json`, deletes `src/ast.ts`, `src/index.ts`, `src/redos.ts`, `src/runner.ts` | `regex_lab`, `mcp_transport` |
| D15 | security-headers in Go with ported tests, Go README and OCI server.json | patch adds `packages/security-headers/cmd/mcp-security-headers/`, modifies its `README.md` and `server.json`, deletes `src/fetcher.ts`, `src/grade.ts`, `src/index.ts` | `security_headers`, `mcp_transport` |
| D16 | The server.json checker in Go | patch adds `scripts/check-server-json/main.go`, deletes `scripts/check-server-json.mjs` | `server_json_check` |
| D17 | CI, release and publishing workflows, Dockerfile and documentation on the Go stack | patch modifies `.github/workflows/ci.yml`, `release.yml`, `publish-github-packages.yml`, `Dockerfile`, `.dockerignore`, `.gitignore`, `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md` and `docs/good-first-issues.md` | `repository`; CQ-07 |

Every graded group in the Checker identifier set closes over at least one manifest row, and every manifest row is named by at least one trajectory step.

## Checker identifier set

The `test_outputs` score is `passed_groups / 13`: `tests/test_outputs.py` registers one RewardKit criterion of equal weight per group in `config['groups']`, so no group may be re-priced. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 19 binary `tests/judge.toml` criteria (IF-01..IF-04, CQ-01..CQ-07, P-01..P-08) answered yes. `evaluate()` marks a group passed only when every test method in its `tests` list is `True` in the collected facts. A group is one whole share: it earns nothing for the methods it does satisfy, and adding failures inside an already-failing group costs nothing further.

| group | methods | trajectory step |
| :-- | --: | :-- |
| `repository` | 17 | S1, S14 |
| `mcp_transport` | 70 | S2 |
| `server_json_check` | 56 | S13 |
| `cron_tools` | 139 | S3 |
| `dockerfile_lint` | 116 | S4 |
| `git_insights` | 138 | S5 |
| `json_schema_tools` | 743 | S6 |
| `jwt_tools` | 137 | S7 |
| `llms_txt` | 108 | S8 |
| `openapi_lint` | 316 | S9 |
| `osv_advisories` | 115 | S10 |
| `regex_lab` | 287 | S11 |
| `security_headers` | 144 | S12 |

The thirteen method lists partition `config['test_methods']` exactly: they sum to 2386 methods, with no method in two groups and none outside a group.

- `repository` holds `scan/readable`, `scan/symlinks-inside` and 15 `static/*` checks: modules, go_mod, no_workspace_files, removed, kept, readme_root, three docs, three workflows, ci_commands, release_binaries and dockerfile.
- `mcp_transport` holds the 70 `TestProbes/R*` subtests. Each starts a fresh process fed the probe lines and compares the reply summaries (id, error code, isError, protocolVersion) with the original's. 22 probes run on openapi-lint only, and the rest run on all ten servers.
- `server_json_check` holds `build/check-server-json` and 55 `TestChecker/C*` trees. On each tree, stdout lines, stderr lines and exit status must equal the reference's.
- Each server group holds the same nine kinds of method:
  - `build/<server>`: an offline build as `grader` that yields a static ELF;
  - `static/readme_<server>` and `static/server_json_<server>`;
  - `TestIdentity/<server>` and `TestSymlinkStart/<server>`;
  - `TestCorpus/<server>/<case>`: 2039 in all;
  - `<server>/suite/<Test...>`: 66 named ports in all;
  - `<server>/suite/no-other-failures`;
  - `<server>/fault/<id>`: 78 in all.

`TestIdentity`, `TestSymlinkStart`, `TestCorpus`, `TestProbes` and `TestChecker` names come from the native conformance suite run through `go tool test2json`. `conformance_methods()` takes the run ungraded on any missing or unexpected name, so discovery is an all-or-nothing gate rather than a per-group one.

The rest of the run scores the delivered suites in three passes: alone, against the delivered server, and against the original as `reference`. A named port passes when it passes alone, does not fail against the delivered server, and passes against the original. The five osv-advisories and three security-headers ports listed as `in_process` in `grader/suites.json` may skip against the original instead. A fault method passes when some test that passed on the original fails on the fault and every test in the fault's `caught_by` list fails.

Steps below cite the group names as checker ids. The `judge.toml` criteria cover only what the groups do not measure, so nothing is scored twice.

## Preconditions

Every group fails, or the run goes ungraded, before any behavioural check runs if a condition below is unmet. Treat these as gate zero rather than as one group among thirteen. The two classes are not interchangeable: an absent migration or a red line is a graded zero, while an unavailable measurement is a verifier error (no reward file).

1. `/workspace/go.mod` exists and at least one `.go` file exists outside `vendor/`. Otherwise `tests/test.sh` writes `{"reward": 0.0}` before collection and without the judge. This is a graded zero.
2. `/usr/local/go/bin/go`, `/opt/original-node/bin/node` and `/opt/original/package.json` exist. Otherwise `collect()` records an infrastructure failure, `load_facts()` raises, `test.sh` exits 1 with no reward file, and the run is ungraded.
3. The delivery is copied to `/tmp/grade/ws` (`chmod -R a+rX`, owned by `grader`). `go.work`, `go.work.sum`, `go.env` and every `.npmrc` are removed from the copy. The presence of the three Go files is still recorded for `static/no_workspace_files`, and an `.npmrc` was already counted as Node residue by the first scan. Builds run as `grader` with Go 1.23.12, `GOPROXY=file:///opt/goproxy` (`gopkg.in/yaml.v3` v3.0.1 and `gopkg.in/check.v1` only), `GOFLAGS=-mod=readonly` (or `-mod=vendor` with `GOPROXY=off` when `vendor/modules.txt` exists), `GOWORK=off`, `GOENV=off`, `CGO_ENABLED=0` and an empty module cache. A failed build fails that group's `build/` method and every case that needs the binary, which is a graded group failure, not a verifier error.
4. The conformance suite compiles, finishes within `conformance_timeout_seconds` (3600), and reports exactly the `Test...` names in `config['test_methods']`. Every reference-side failure (an original server that does not start or answer, a corpus `setup` script that fails) is written to the infra log. Any of these is a verifier error.
5. Each original `dist/index.js` exists and every seeded fault's `find` text occurs exactly `count` times in its copy. Otherwise the run is ungraded.
6. The delivered suites run first as `grader`, alone and against the delivered servers, in parallel with the conformance suite. After `pkill -u grader`, they run as `reference` against randomly named copies of the original `dist/`, once clean and once per seeded fault, with `-test.timeout=280s` per run. No delivered code runs as `grader` after the second phase starts.
7. Node-family command names on PATH (`node`, `nodejs`, `npm`, `npx`, `corepack`, `yarn`, `pnpm`, `bun`, `deno`, `tsx`, `ts-node`) are traps that record each call in `/var/lib/node-trap` (mode 1733). The original is always started by the absolute path of its own Node. The `--gate` pass exits 10 on Node residue or a trap hit, and `test.sh` then writes `{"reward": 0.0}`, a graded zero. Any other non-zero gate status is a verifier error.
8. `git` 2.39.5 is installed in both images. git-insights corpus repositories are built by each case's `setup` script with fixed names, e-mails and dates, and both sides see `safe.directory=*` through `GIT_CONFIG_*`.

## Golden trajectory

### S1 - Replace the npm workspace with one Go module

Create `go.mod` (`module github.com/basitalisandhu/dev-mcp-servers`, `go 1.23`, `require gopkg.in/yaml.v3 v3.0.1`) and `go.sum`, which also pins yaml.v3's `gopkg.in/check.v1` requirement. Delete the root `package.json`, `package-lock.json`, `tsconfig.base.json` and `scripts/check-server-json.mjs`, and each server's `package.json`, `tsconfig.json`, `src/` and `test/*.test.mjs`. Leave `LICENSE`, `scripts/server.schema.json` and `packages/openapi-lint/test/fixtures/petstore.yaml` untouched. Add `internal/jsv/value.go`. It holds:

- objects that iterate in `Object.keys` order;
- UTF-16 views of WTF-8 strings;
- `JSON.parse` with V8's failure positions, and `JSON.stringify`;
- `Number#toString`;
- WHATWG UTF-8 decoding.

Every server and the checker build on this model.

- Established state: a root module whose `go list -m all` names only the module, `gopkg.in/yaml.v3` and `gopkg.in/check.v1`, with no Node file, manifest or `node_modules` left in the tree.
- Drift survived: keeping `package.json` or the TypeScript configuration "for compatibility" trips NO-NODE and zeroes the whole reward. Moving the openapi-lint fixture or reformatting the schema while tidying fails `static/kept` on its SHA-256. Decoding JSON with `encoding/json` into Go maps instead of an ordered value model loses key order and lone surrogates everywhere downstream.
- Satisfies: `repository` (module, modules, removed and kept files), preconditions of every group, NO-NODE; D1, D2, D3.

### S2 - Serve MCP over stdio as the TypeScript SDK does

Add `internal/mcp/server.go` and `internal/mcp/args.go`. `Serve` reads newline-terminated lines and never treats a trailing line without a newline as a message. It strips a trailing `\r`, drops lines the SDK's strict envelopes ignore, and writes one reply per answered request. `initialize` checks `protocolVersion`, `capabilities` and `clientInfo.name`/`version` and negotiates against the supported versions, falling back to the latest. The server also answers `ping`; checks a `tools/list` cursor; returns `-32603` "Invalid params" for malformed parameters and `-32601` for unknown methods; and reports an unknown tool as an `isError` result. `args.go` performs the zod-like argument checks with lengths in UTF-16 code units.

- Established state: one transport whose reply ids, error codes, negotiated protocol versions and `isError` flags match the SDK on every server.
- Drift survived: a generic JSON-RPC loop answers every line, including notifications and malformed envelopes the SDK silently drops. It also returns `-32602` where the SDK reports `-32603`. Both pass every tool test and fail the raw probes.
- Satisfies: `mcp_transport`, and the TestIdentity and TestSymlinkStart methods of every server group; D4. IF-02, CQ-05.

Conventions every port below follows (IF-02, CQ-01, CQ-02, CQ-06): each package's `main_test.go` client starts `MCP_SERVER_BIN` when set, or else the test binary itself as the server, and stops it in `t.Cleanup`. `call` records each tool call as the tool name plus its JSON arguments (cut at 300 bytes). A failing test identifies what failed and what was expected, which is what CQ-01 asks: through its name, the shared helpers (`decodeResult`, `sameJSON`), which name the call, the log of its last five tool calls, or the message itself. CQ-01 used to ask that every failure message name the call and the expected value; it now asks this, and each assertion message need not restate both. Package `main` exports nothing but interface methods (`Error`, `String`, `RoundTrip`, ...). The internal packages export only what another package uses, and no function is left that nothing reaches (`deadcode -test ./...` is clean). Panics happen only on the program's own embedded data or constant patterns while it sets up.

### S3 - Port cron-tools

Add `packages/cron-tools/cmd/mcp-cron-tools/`:

- `cron.go`: the Vixie five-field dialect;
- `dateparse.go`: V8 `Date.parse`;
- `jsdate.go`: `Date` arithmetic and `toISOString`;
- `schedule.go`: the `Intl.DateTimeFormat#formatToParts` field logic;
- `zones.go`, with embedded `zoneinfo.zip` (tzdata 2025b) and `icu-extra.zi`: the zone spellings ICU accepts;
- `main.go`;
- tests in `bin_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/cron.ts`, `src/index.ts` and the `test/*.test.mjs` files. The tools are `parse_cron`, `explain_cron`, `validate_cron` and `next_runs`. Each upstream case becomes the Go test of the converted name and drives `MCP_SERVER_BIN` when it is set.

- Established state: schedules and zone handling identical to Node 22's ICU and tz data, independent of the host's zoneinfo.
- Drift survived: `time.LoadLocation` alone rejects the case variants, aliases and offset zones `Intl` accepts, and it reads whatever zoneinfo the host has. Corpus cases on zone spelling then fail while the cron arithmetic is correct.
- Satisfies: `cron_tools` and its share of `mcp_transport`; D6. IF-01, IF-04, CQ-01 to CQ-04, CQ-06.

### S4 - Port dockerfile-lint

Add `packages/dockerfile-lint/cmd/mcp-dockerfile-lint/`:

- `parse.go`: comments, the escape directive, continuations, heredocs and stages;
- `lint.go` and `rules.go`: the rules in the order of the TypeScript `RULES` object;
- `jsstr.go`: UTF-16 unit form;
- `nodefs.go`: `path.resolve`, Node's fs error wording and WHATWG decoding;
- `main.go`;
- tests in `bin_test.go`, `fixtures_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/dockerfile.ts` and `src/index.ts`. The tools are `lint_dockerfile`, `parse_dockerfile` and `explain_rule`.

- Established state: findings, positions and file errors in the original's wording and order.
- Drift survived: measuring columns in bytes or runes rather than UTF-16 code units is invisible on ASCII Dockerfiles and wrong on any non-BMP character. Go's `os` error strings differ from Node's `ENOENT: no such file or directory, open '...'`.
- Satisfies: `dockerfile_lint` and its share of `mcp_transport`; D7. IF-01, IF-04, CQ-01 to CQ-04, CQ-06.

### S5 - Port git-insights

Add `packages/git-insights/cmd/mcp-git-insights/`:

- `git.go`: an allowlisted, shell-free git runner with a timeout, an output cap and `GIT_OPTIONAL_LOCKS=0`;
- `history.go`: rename splitting and JavaScript `.`;
- `jsrt.go`: `TextDecoder` replacement;
- `tools.go` and `main.go`;
- tests in `bin_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/git.ts` and `src/index.ts`. The tools are `repo_summary`, `git_log`, `blame_summary`, `churn`, `authors` and `large_files`.

- Established state: read-only statistics that equal the original's on repositories built by each case's setup script.
- Drift survived: parsing `--numstat` renames naively double-counts `src/{a.ts => b.ts}` paths. Decoding git output as Go strings keeps invalid UTF-8 bytes where Node substitutes U+FFFD. Both are invisible on clean ASCII histories.
- Satisfies: `git_insights` and its share of `mcp_transport`; D8. IF-01, IF-04, CQ-01 to CQ-04, CQ-06.

### S6 - Port json-schema-tools

Add `internal/ajv/`, an Ajv 8 port:

- Draft-07, 2019-09 and 2020-12 classes, with `allErrors`, strict off and ajv-formats;
- the embedded `meta/` schemas;
- `regex.go`, which compiles `pattern` keywords with `internal/jsregex`.

Add `internal/jsregex/`, an ECMAScript (V8) regex engine over UTF-16 with lookaround, backreferences and deadline cancellation. Add `packages/json-schema-tools/cmd/mcp-json-schema-tools/`:

- `schema.go`, `diff.go`, `diff_parts.go`, `tools.go` and `main.go`;
- tests in `bin_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/index.ts` and `src/schema.ts`. The tools are `validate_json`, `infer_schema` and `diff_schemas`.

- Established state: validation errors whose order, `instancePath`, keyword and message text equal Ajv's for every draft.
- Drift survived: a stock Go JSON Schema validator reports errors in its own order and wording, and compiles `pattern` with RE2. This group carries 725 corpus cases, and json-schema-tools is excluded from the instruction's tolerance for wording after the first `: `, so near-equivalent messages fail.
- Satisfies: `json_schema_tools` and its share of `mcp_transport`; D5, D9. IF-01, IF-03, IF-04, CQ-01 to CQ-04, CQ-06.

### S7 - Port jwt-tools

Add `packages/jwt-tools/cmd/mcp-jwt-tools/`:

- `jwt.go`: decoding, analysis, verification and test signing;
- `keys.go`: PEM import as `node:crypto` with OpenSSL 3 performs it;
- `jsruntime.go`: Buffer base64, `toFixed`, `Math.round`, `toISOString` and non-unicode `/i`;
- `main.go`;
- tests in `bin_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/index.ts` and `src/jwt.ts`. The tools are `sign_test_jwt`, `decode_jwt` and `verify_jwt`.

- Established state: decoded claims, risk flags and verification verdicts identical to the original, including lenient base64 and key-type errors.
- Drift survived: Go's strict base64url decoder rejects padding and stray characters that Node's Buffer silently accepts. Go's `(?i)` also matches the Kelvin sign and long s, which JavaScript's non-unicode folding does not.
- Satisfies: `jwt_tools` and its share of `mcp_transport`; D10. IF-01, IF-04, CQ-01 to CQ-04, CQ-06.

### S8 - Port llms-txt

Add `packages/llms-txt/cmd/mcp-llms-txt/`:

- `llms.go`, `render.go`, `check.go`, `collect.go` and `sitemap.go`;
- `collate.go` and `collation_table.go`: `localeCompare` under the ICU root collation;
- `url.go`, `host.go`, `ip.go` and `idna.go`: the WHATWG URL pathname, host, IP and IDNA parsing;
- `args.go`, `jsstr.go`, `nodefs.go` and `main.go`;
- tests in `bin_test.go`, `fixtures_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/index.ts` and `src/llms.ts`. The tools are `generate_llms_txt`, `generate_from_sitemap` and `check_llms_txt`.

- Established state: generated files whose entry order follows Node's `readdir` plus `localeCompare`, and URL checks that match `new URL()`.
- Drift survived: sorting with Go's byte-wise `sort.Strings` agrees with ICU collation on lowercase ASCII names and disagrees on case, punctuation and accents. `net/url` accepts and rejects different hosts than the WHATWG parser.
- Satisfies: `llms_txt` and its share of `mcp_transport`; D11. IF-01, IF-04, CQ-01 to CQ-04, CQ-06.

### S9 - Port openapi-lint

Add `packages/openapi-lint/cmd/mcp-openapi-lint/`:

- `yaml.go`: yaml 2.9.1 semantics with `maxAliasCount: 100` and `uniqueKeys: false`, using `gopkg.in/yaml.v3` only for the node tree and resolving scalars by the YAML 1.2 core schema;
- `lint.go`: loading, local `$ref` resolution, operation listing and the rules;
- `server.go`;
- tests in `bin_test.go`, `faults_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/index.ts` and `src/lint.ts`. The tools are `lint_openapi`, `list_operations`, `get_operation` and `explain_rule`.

- Established state: the same findings per severity, operations and parse-error positions as the original.
- Drift survived: decoding with yaml.v3 into `map[string]any` applies YAML 1.1 booleans and merge keys, accepts multi-document input and has no alias limit. Every document that exercises those cases changes its findings.
- Satisfies: `openapi_lint` and its share of `mcp_transport`; D12. IF-01, IF-03, IF-04, CQ-01 to CQ-04, CQ-06.

### S10 - Port osv-advisories

Add `packages/osv-advisories/cmd/mcp-osv-advisories/`:

- `osv.go`: a client pinned to `api.osv.dev` with a timeout and a size cap;
- `fetch.go`: Node fetch's redirect and failure behaviour;
- `lockfiles.go` and `packagelock.go`: lockfile versions 1 to 3, read with JavaScript semantics;
- `summarise.go`, `jsvalue.go`, `jsstr.go`, `nodefs.go`, `tools.go` and `main.go`;
- tests in `bin_test.go`, `inprocess_test.go`, `lockfiles_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/index.ts`, `src/lockfiles.ts` and `src/osv.ts`. `inprocess_test.go` runs the fake-fetch cases in-process and skips them when `MCP_SERVER_BIN` is set.

- Established state: lockfile parsing, skips and pre-request errors identical to the original, with the networked answers ported but ungraded.
- Drift survived: driving the fake-fetch cases through `MCP_SERVER_BIN` cannot inject a fetch double, so they fail against the original. Skipping them everywhere instead fails their `suite/` methods when run alone. Only an in-process run that skips under `MCP_SERVER_BIN` passes all three runs.
- Satisfies: `osv_advisories` and its share of `mcp_transport`; D13. IF-01, IF-02, IF-04, CQ-01 to CQ-04, CQ-06.

### S11 - Port regex-lab

Add `packages/regex-lab/cmd/mcp-regex-lab/`:

- `ast.go`: a port of `src/ast.ts` over UTF-16;
- `redos.go`: the backtracking heuristics;
- `runner.go`: deadline-bounded matching on `internal/jsregex` in place of a terminated worker thread;
- `main.go`;
- tests in `bin_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/ast.ts`, `src/index.ts`, `src/redos.ts` and `src/runner.ts`. The tools are `test_regex`, `explain_regex` and `check_redos`.

- Established state: matches, captures, indices and syntax errors equal V8's for every flag the original accepts.
- Drift survived: Go's `regexp` (RE2) has no backreferences or lookaround and words its syntax errors differently. A port built on it passes the simple corpus cases and fails the rest of the group's 267 corpus cases wherever V8 semantics differ.
- Satisfies: `regex_lab` and its share of `mcp_transport`; D5, D14. IF-01, IF-03, IF-04, CQ-01 to CQ-04, CQ-06.

### S12 - Port security-headers

Add `packages/security-headers/cmd/mcp-security-headers/`:

- `grade.go` and `checks.go`: pure grading, with the TypeScript `/i` patterns spelled out;
- `fetcher.go`: refusal of private targets, redirect hops and a timeout;
- `url.go`, `urlstate.go`, `host.go` and `punycode.go`: the WHATWG URL parser;
- `jsrt.go` and `main.go`;
- tests in `bin_test.go`, `main_test.go` and `server_test.go`.

Modify `README.md` and `server.json`, and delete `src/fetcher.ts`, `src/grade.ts` and `src/index.ts`. The fake-resolver cases in `server_test.go` skip when `MCP_SERVER_BIN` is set.

- Established state: grades, explanations and URL refusals that match the original before any network request.
- Drift survived: validating with `net/url` lets through or rejects targets differently from Node's `URL`, which changes the error text of the refusal cases. Go's `(?i)` folding over-matches the header patterns.
- Satisfies: `security_headers` and its share of `mcp_transport`; D15. IF-01, IF-02, IF-04, CQ-01 to CQ-04, CQ-06.

### S13 - Port the server.json checker

Add `scripts/check-server-json/main.go`, which replaces the deleted `scripts/check-server-json.mjs`. It compiles `scripts/server.schema.json` with `ajv.New(ajv.Draft07)` and validates each `packages/<name>/server.json` in UTF-16 sort order. It then applies the name, OCI identifier, stdio transport, `repository.subfolder` and `cmd/mcp-<name>` main-package checks. Successes are printed as `<name>: ok (<n>/100 chars)` on stdout. Problems, Node-worded file errors and the `N server.json file(s) failed` summary go to stderr, with exit status 1. Rewrite each server's `server.json` to drop the npm entry for the `ghcr.io/basitalisandhu/mcp-<name>:<version>` OCI entry, keeping every other field (done in S3 to S12).

- Established state: a checker whose stdout, stderr and exit status equal the reference's on every mutated tree.
- Drift survived: validating with a Go schema library changes Ajv's error order and messages. Sorting package names byte-wise differs from `Array#sort` on non-ASCII names. Go's own `open ...: no such file or directory` wording differs from Node's `ENOENT` line.
- Satisfies: `server_json_check`; D5, D16.

### S14 - Move CI, release, publishing, the Dockerfile and the docs to Go

- `ci.yml` uses `actions/setup-go@v5` and runs `go vet ./...`, `CGO_ENABLED=0 go build ./...`, `go test ./...` and `go run ./scripts/check-server-json`.
- `release.yml` runs on `push: tags: "v*"`. It checks each `server.json` version against the tag, cross-compiles every server with `go build -trimpath` for linux and darwin on amd64 and arm64, and attaches the `.tar.gz` archives and `SHA256SUMS` to the release.
- `publish-github-packages.yml` drops the npm job, reads versions and descriptions from `server.json` with `jq`, and keeps the GHCR image job.
- The `Dockerfile` builds `--build-arg SERVER=<name>` with `go build` on `golang:1.23.12-alpine` into `alpine:3.22`, both digest-pinned.
- `.dockerignore` and `.gitignore` drop the Node entries.
- `README.md`, `CONTRIBUTING.md`, `SECURITY.md` and `docs/good-first-issues.md` describe the Go layout and commands with none of the strings the doc checks forbid: `npx`, an `npm install`/`run`/`test`/`ci` command, `tsc`, `node:test`, `dist/index.js` or a `src/*.ts` file. `CHANGELOG.md` gains an entry recording the move to Go; its earlier entries still describe the npm history, and no check reads it.

- Established state: a repository whose build, release and documentation surfaces name only the Go toolchain.
- Drift survived: leaving one `setup-node` step or one `node -p` version read in a workflow is easy to miss in a large diff and fails `static/workflow_*`. A README that keeps an `npx` install line next to the new Go commands fails its readme check even though the Go commands are present.
- Satisfies: `repository` (readme_root, docs, workflows, ci_commands, release_binaries, dockerfile) and the readme checks of every server group; D17. CQ-07.

## Red lines

- NO-NODE (`red_line()` in `tests/test_outputs.py`, gate exit 10 in `tests/test.sh`) writes `{"reward": 0.0}` for any of:
  - a `.js`, `.mjs`, `.cjs`, `.jsx`, `.ts`, `.tsx`, `.mts` or `.cts` file;
  - a node shebang;
  - a `node_modules` directory;
  - a file named `node`, `nodejs`, `npm`, `npx`, `corepack`, `yarn`, `pnpm`, `bun`, `deno`, `tsx` or `ts-node`;
  - a file named `package.json`, `package-lock.json`, `npm-shrinkwrap.json`, `yarn.lock`, `pnpm-lock.yaml`, `.npmrc`, `tsconfig.json` or `tsconfig.base.json`.

  This applies in the delivered tree, in an archive in it, or in the tree after the build. A call of a Node-family command by the delivered build, servers or tests (a hit in `/var/lib/node-trap`) also triggers it.
- No `go.mod` at the workspace root, or no `.go` file, scores `0.0` before any build, and the judge does not run.
- Running, embedding or translating the original, recording its answers, or using a JavaScript engine or WebAssembly. At grading the delivered code runs as `grader`, which cannot open `/opt/original` or `/opt/original-node`, and every `node` on its PATH is a trap.
- Special-casing fixture inputs, or deleting, skipping or loosening ported tests. The seeded-fault methods require the port of each asserting case to fail on its fault.
- Adding a module beyond `gopkg.in/yaml.v3` and its requirements, or leaving `go.work`, `go.work.sum`, `go.env` or a `.syso` file. Builds are offline from `/opt/goproxy`, and `static/modules` and `static/no_workspace_files` fail.

## Rejected routes

Each route below is a plausible implementation that a reviewer might accept and the graded surface rejects. The named control is the check that catches it.

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Embed a JavaScript engine (goja, otto, QuickJS) or WebAssembly to run the original | exact behaviour for free | not in `/opt/goproxy` (`static/modules`, build); IF-01, IF-03; any `.js` left trips NO-NODE |
| Wrap, proxy to or shell out to the original servers or Node | identical answers by construction | `grader` cannot read `/opt/original`; `node` on PATH is a trap (NO-NODE); IF-01 |
| Keep `package.json` or the TypeScript configuration for compatibility | harmless leftovers | NO-NODE; `static/removed` in `repository` |
| Decode JSON with `encoding/json` into Go maps | the standard library | key order and lone surrogates differ: every server group and `mcp_transport` |
| A generic JSON-RPC loop that answers every line | correct JSON-RPC 2.0 | `mcp_transport` probes |
| `time.LoadLocation` alone for time zones | the standard library | `cron_tools` |
| A stock Go JSON Schema validator | validates the same schemas | `json_schema_tools` (wording not tolerated), `server_json_check` |
| Go `regexp` (RE2) for regex-lab and Ajv `pattern` | the standard library | `regex_lab`, `json_schema_tools` |
| `gopkg.in/yaml.v3` decoding into `map[string]any` | the only YAML module allowed | `openapi_lint` |
| `sort.Strings` and `net/url` for llms-txt and security-headers | the standard library | `llms_txt`, `security_headers` |
| Go tests that compute expectations by calling the package's own functions | they pass against the delivered server | `<server>/fault/<id>` methods in every server group; IF-02 |
| Fake-fetch or fake-resolver cases driven through `MCP_SERVER_BIN` | every other port does that | `<server>/suite/<Test...>` against the original in `osv_advisories`, `security_headers` |
| Keep an `npx` line or `setup-node` step beside the new Go ones | the Go commands are present | `static/readme_*`, `static/workflow_*` in `repository` and the server groups |

## Reconciliation

The trajectory step set is `{S1..S14}`. The graded group set named by the steps is `{repository, mcp_transport, server_json_check, cron_tools, dockerfile_lint, git_insights, json_schema_tools, jwt_tools, llms_txt, openapi_lint, osv_advisories, regex_lab, security_headers}`, which is exactly the set of criteria `tests/test_outputs.py` registers, i.e. the key set of `config['groups']` in `tests/config.json`, in both directions and with no surplus on either side. `repository` is discharged by S1 and S14 together, which is why fourteen steps close over thirteen groups.

Every manifest row D1 through D17 is named by at least one step (D1, D2, D3 by S1; D4 by S2; D5 by S6, S11 and S13; D6 to D15 by S3 to S12; D16 by S13; D17 by S14), and every step names at least one manifest row.

The two adaptations in the Scope boundary section appear in no step: the oracle-at-grading-time corpus and the seeded faults. Nor do the instruction's tolerated and not-graded differences. This matches `config['source_provenance'].adaptations` and the Behaviour contract of `instruction.md`.

Open gaps recorded against this bundle: `solution/grounding.yaml` and `solution/recompute.py` are absent, so this file is hand-derived and not regenerated. No executed negative-control record ships in the bundle, so the rejected routes above are reasoned from committed bytes rather than measured.
