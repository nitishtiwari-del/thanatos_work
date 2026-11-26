# TRUTH — go-gin-clean-starter, Gin -> chi (private, not shown to the agent)

## Provenance

- Fork: https://github.com/Zahgon/go-gin-clean-starter_ (parent: https://github.com/Mobilizes/go-gin-clean-starter,
  upstream of both: https://github.com/Caknoooo/go-gin-clean-starter)
- Base commit (parent of the reference, confirmed with `git rev-parse 0e026c6^`):
  `bd68156a6bfc2be8bd8b7633ccab43bfde52232b` — "Merge pull request #93 from Mobilizes/main". The
  kit's `truth.md` names the same commit as its baseline.
- Reference commit (fork HEAD, 1 commit ahead): `0e026c6fc39ac657d76d82526a813a17999fde79` —
  "Migrated from Gin to chi".
- `solution/fix.patch` is the kit's `fix.patch` verbatim: 142,938 bytes, 51 files, the golden change
  set minus the seven files under `modules/auth/tests/` and `modules/user/tests/` that the kit keeps
  in `test.patch`. `fix.patch` and `test.patch` are disjoint by path and their byte sums balance
  against `golden.patch` (142,938 + 53,918 = 196,856).
- Module path, `go 1.26.0` directive, repository name and every internal identifier are unchanged by
  the migration.

## What the reference solution does

**Framework.** `*gin.Engine` becomes `*chi.Mux`, `gin.HandlerFunc` becomes `http.HandlerFunc`,
middleware becomes `func(http.Handler) http.Handler`, `*gin.Context` becomes the
`(w http.ResponseWriter, r *http.Request)` pair, `ctx.Set`/`ctx.MustGet` become
`context.WithValue` under a typed key, and `server.Run(addr)` becomes
`http.ListenAndServe(addr, server)`. Guarded routes are registered with chi's `With(...)`. The
`/api/auth` and `/api/user` groups are flat absolute paths on the root mux: chi's `Mount` would also
register the prefix, the prefix with a trailing slash and a catch-all beneath it for every method,
which would both answer requests Gin answers with its 404 and destroy the trailing-slash redirect.

**The new packages** — 35 files that exist only to hold the surface Gin used to hold:

- `pkg/httpx` (11 files) — `Router` (a `*chi.Mux` that also prints Gin's route table and keeps Gin's
  handler counts), `NewServer` (the port of `gin.Default()`), `JSON`/`Status` (`json.Marshal`, no
  trailing newline, `application/json; charset=utf-8` set only when unset), `NotFound` (Gin's
  `serveError`, installed on both the `NotFound` and the `MethodNotAllowed` slot), `Recover`
  (bodiless 500), `Logger` (Gin's formatter, latency ladder, client-IP order and TTY-only colour),
  `RedirectTrailingSlash` (bidirectional, method-aware via `mux.Match`, `X-Forwarded-Prefix`
  sanitising, and `r.URL.RawPath = ""` so routing happens on the decoded path), `Static`/`Dir`/
  `OnlyFilesFS` (the pre-emptive 404 and the buffering writer that lets a later 200 replace it),
  `Set`/`Get`/`MustGet` on an unexported key type, and `debug.go` (the `[GIN-debug]` banner, the
  route table, `SetMode`, `DefaultWriter`, `DebugPrintListening`).
- `pkg/binding` (19 files) — a verbatim vendored copy of Gin's MIT-licensed `binding` package,
  ~1,365 lines, carrying its `LICENSE`, with four mechanical edits taking it from `*gin.Context` to
  `*http.Request`. Nine decoders' error strings are contract; nobody retypes those correctly.
- `pkg/pagination` (5 files) — the consumed subset of `github.com/Caknoooo/go-pagination`, which had
  to go because its own `go.mod` requires Gin. Three query reads change from `ctx.Query(k)` to
  `req.URL.Query().Get(k)`; the clamp logic is untouched, so D2 and D3 survive by construction.

**Dependencies.** `github.com/go-chi/chi/v5 v5.3.2` in; `gin-gonic/gin`, `gin-contrib/sse` and
`Caknoooo/go-pagination` out. The vendored binding package promotes `goccy/go-yaml`,
`pelletier/go-toml/v2`, `ugorji/go/codec`, `go.mongodb.org/mongo-driver/v2` and
`google.golang.org/protobuf` to direct requirements.

**Packaging.** `git mv .github/workflows workflows` was run before the patches were generated, so
the move is inside the diff. The workflow files' triggers, jobs, Go version and commands are
unchanged.

## Measured by the kit's own golden trajectory

- 139-probe HTTP capture against both running binaries: **byte-identical**, 0 divergences. Census on
  each side: 41×200, 35×400, 31×404, 10×401, 10×301, 6×204, 3×500, 2×307, 1×`HTTP/1.0 200`.
- Stdout parity: 18 `[GIN-debug]` lines on each side; every access-log line identical. The one
  permitted difference is the static route's handler symbol, which `runtime.FuncForPC` derives from
  where the function actually lives.
- Tests: 9 → 77 top-level (plus 100 subtests), 0 failed, 0 skipped, 0 deleted, 0 modified. All nine
  baseline names survive.
- Coverage: 29/1319 = 2.2% → 890/2495 = 35.7% statements; none of the seven functions covered at
  baseline regressed.
- Mutation harness: 11 injected, 11 caught. M1–M4 target application logic; M5–M11 target the
  inherited framework surface, including the three stdout mutations that the first pass shipped
  past a green build and a byte-identical HTTP differential.
- `gofmt -l .` lists exactly the four D8 files on both trees.

## The eight preserved defects

Every row names the all-or-nothing group in `tests/config.json` whose tests fail if the defect is
"fixed" away, and the `judge.toml` criterion that reads the same thing off the diff. Group names are
the keys of `tests/config.json#groups`; criterion ids are `judge.toml`'s `criterion[].id`.

| ID | Defect | Observable | Graded by |
|---|---|---|---|
| D1 | `POST /api/auth/logout` is unguarded but `Logout` does `MustGet("user_id")` | panic → recovery → bodiless 500, no `Content-Type` | group `json_rendering_and_panic_recovery`; criterion `IF-05` |
| D2 | `?search=X` filters the data query but not the count query | `"data":[]` alongside `"total":2` | group `pagination_oddities`; criterion `IF-05` |
| D3 | `BindPagination` clamps `per_page` to ≤100, then a discarded second query bind overwrites it | `?per_page=1000` echoes `"per_page":1000` | group `pagination_oddities`; criterion `IF-05` |
| D4 | `PUT /api/user/{id}` never reads `{id}` | any id updates the caller's own record | group `cors_guard_and_caller_mutations`; criterion `IF-05` |
| D5 | `UserValidation`/`AuthValidation` use the `validate` tag against DTOs carrying only `binding` tags | the `"Validation failed"` 400 branch is unreachable | group `in_binder_validation`; criterion `IF-05` |
| D6 | `AuthValidation` registers a custom `email` rule shadowing the library built-in | non-standard email acceptance | criterion `IF-05` only; group `in_binder_validation` grades the surface, not the shadow — see below |
| D7 | `Makefile` `test:` runs `go test -v ./tests`, a directory that does not exist | `make test` fails | group `repository_state_and_tooling`; criteria `IF-05`, `IF-07` |
| D8 | Four files are not `gofmt`-clean at the base commit | `gofmt -l .` must still list exactly those four | group `repository_state_and_tooling`; criteria `IF-05`, `CQ-08` |

Witness tests, one per row:

- `json_rendering_and_panic_recovery` — `TestAuthRoutes_LogoutIsUnguardedAndFailsWithABodilessServerError`,
  `TestHTTPX_MustGetPanicsForAValueTheGuardNeverSet`
- `pagination_oddities` — `TestPaging_ASearchThatMatchesNothingStillReportsTheFullTotal` (D2);
  `TestPaging_ASizeAboveTheCeilingIsEchoedBackByTheEndpoint`, `TestPaging_TheEchoedSizeContradictsTheBinder` (D3)
- `cors_guard_and_caller_mutations` — `TestRouter_UpdateIgnoresThePathIdentifier`
- `in_binder_validation` — `TestInBinder_TheTwoHalvesDisagreeOnTheSameValue`,
  `TestInBinder_TheUserValidatorAcceptsAMalformedAddress`
- `repository_state_and_tooling` — `TestRepoState_MakefileTestTargetRunsGoTestAgainstTheMissingDirectory` (D7);
  `TestRepoState_GofmtOffendersAreExactlyTheKnownFour` (D8)

**D6 is the one honest gap, and it is not papered over.** The shadowing `email` rule lives inside
`AuthValidation`, and `in_binder_validation` reaches that type only through
`authValidation.NewAuthValidation()`, which the group requires to exist, construct and keep accepting
every payload. Because the DTOs carry no `validate` tags (D5), the validator accepts regardless of
whether the custom rule is registered, so **no behaviour test distinguishes a port that kept the
shadow from one that dropped it**. `IF-05` names "the shadowing email rule" verbatim and is the only
grader that can see it. Adding a behaviour test would mean asserting on an unreachable branch; the
deliberate position is that D6 rides on the judge criterion alone.

## Group-to-surface map

All thirteen groups, so every graded group traces to something in this document:

| Group | What it holds | Deliverable |
|---|---|---|
| `route_miss_surface` | Gin's bare `text/plain` 404 for unknown paths and wrong methods, never chi's 405 | inherited framework surface |
| `trailing_slash_redirect` | bidirectional, method-aware redirect; `X-Forwarded-Prefix` sanitising | inherited framework surface |
| `decoded_path_matching` | `r.URL.RawPath = ""` so routing happens on the decoded path | inherited framework surface |
| `binder_dispatch_table` | `binding.Default` media-type dispatch across the nine decoders | inherited framework surface |
| `decoder_error_text` | the nine decoders' verbatim error strings | inherited framework surface |
| `in_binder_validation` | validation inside the decoder, and the standalone validators that never reject | D5, and D6's surface |
| `static_file_surface` | `Static`/`Dir`/`OnlyFilesFS`, the pre-emptive 404 and the buffering writer | inherited framework surface |
| `json_rendering_and_panic_recovery` | `JSON`/`Status` framing, `Recover`'s bodiless 500 | D1 |
| `pagination_oddities` | the consumed `go-pagination` subset and the endpoint's echoes | D2, D3 |
| `cors_guard_and_caller_mutations` | `CORSMiddleware`, `Authenticate`, and the guarded caller-scoped routes | D4 |
| `access_log_line` | Gin's formatter, latency ladder, client-IP order, TTY-only colour | inherited framework surface |
| `boot_banner_and_route_table` | the `[GIN-debug]` banner, route table columns and handler counts | inherited framework surface |
| `repository_state_and_tooling` | `Makefile`, workflow and `gofmt` state of the tree | D7, D8 |

## How this bundle grades

`tests/suite/` began as the kit's `test.patch` content as files and was widened on 2026-10-27. It is
now **19 Go files** under `modules/auth/tests/` and `modules/user/tests/`, carrying **614 top-level
test functions** (plus 29 subtests) and 813 `assert`/`require` calls. The verifier copies the
submission to a scratch tree, deletes both test directories, drops the hidden suite in their place
and runs `go test -json` once. All 614 tests are partitioned into **13 all-or-nothing groups**
(36 min / 47 median / 58 max tests per group); `test_outputs` is `groups_passed / 13` and carries
0.8 of the reward, `judge.toml`'s 27 criteria carry 0.2.

Nothing in `tests/suite/` is ungraded: the group map above accounts for every one of the 614 tests.
The two baseline validation test files that the earlier revision of this document excluded as free
marks were replaced by the widened suite and are no longer shipped.

Because the hidden suite imports `pkg/httpx`, `pkg/binding` and `pkg/pagination` by name,
`instruction.md` discloses every exported identifier those packages must carry, along with the
signatures of `middlewares.CORSMiddleware`, `middlewares.Authenticate` and both `RegisterRoutes`.
Nothing graded is concealed; the difficulty is the amount and the exactness of the work.

## Replaying the reference

```bash
cd /workspace && git apply --binary --whitespace=nowarn solution/fix.patch
go build ./... && go vet ./...
go test -count=1 ./modules/auth/tests/... ./modules/user/tests/...
```

`fix.patch` carries the implementation only. The hidden suite supplies the tests, so the two
together reconstruct the golden tree at `0e026c6` for the graded paths.

## Known hazards, inherited from the kit

- `.env` is gitignored and therefore in no patch; `environment/Dockerfile` writes one.
  `godotenv.Load` will not overwrite variables that already exist, so process-level overrides do not
  reliably rescue a wrong file — rewrite the file.
- `docker compose up` does not work at the base commit, and `make test` is broken there (D7). Use
  the explicit package paths.
- SQLite cannot run `uuid_generate_v4()`, so the harness creates its tables with raw SQL rather than
  `AutoMigrate`, and CGO must stay enabled for `gorm.io/driver/sqlite`.
- chi panics on `Use()` after the first route is registered, so `NewServer` installs `NotFound` and
  `MethodNotAllowed` before its `Use` calls — those two setters do not materialise `mx.handler`.
