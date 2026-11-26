# TRUTH.md - golang-echo-realworld-example-app, Echo v4.1.16 to Gin v1.12.0

## Provenance

| | |
|---|---|
| fork | https://github.com/Zahgon/golang-echo-realworld-example-app |
| parent | https://github.com/xesina/golang-echo-realworld-example-app |
| base commit | `e578590b51e93440c5bdfdb5a98578679c0ee383` ("use go1.18 in ga") |
| reference commit | `caa9999977dee3f38e48abf313f0561266865c02` ("Migrated from Echo to Gin") |
| ahead commits | 1 |
| upstream diff | 30 files changed, 2583 insertions, 629 deletions |
| base image | `golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437` (go1.25.14, gcc 12.2.0, `GOTOOLCHAIN=local`, `CGO_ENABLED=1`) |

`solution/fix.patch` is the upstream `git diff base..reference` with the `.github/` tree excluded,
the stray `post-migration-fixes.patch` dropped and the judge-gate corrections listed at the end applied. The `.github/` tree is excluded because the agent image's `source` stage deletes `/src/.github`, so a hunk against
`.github/workflows/go.yml` makes `git apply` fail with
`error: .github/workflows/go.yml: No such file or directory` and the gold patch cannot be applied
at all. The upstream diff with only that exclusion is:

```
git -C <clone> diff --binary e578590b51e93440c5bdfdb5a98578679c0ee383..caa9999977dee3f38e48abf313f0561266865c02 -- . ':(exclude).github'
```

The reference commit also adds `post-migration-fixes.patch` (1427 lines) at the repository root: a
plain-English list of every compatibility fix in the migration, with its reasons. It is part of the
upstream diff and therefore part of `solution/fix.patch`, so it lands only in the solution tree and
in the oracle's workspace. The agent's workspace is the base commit, which does not contain it, and
`solution/` is never shipped to the agent. It was kept rather than dropped because `fix.patch` must
stay the upstream diff; if a later validation or QC check objects to it, drop that one file hunk and
record the drop here.

## Target stack

| | base | reference |
|---|---|---|
| framework | `github.com/labstack/echo/v4 v4.1.16` | `github.com/gin-gonic/gin v1.12.0` |
| CORS | `echo/v4/middleware` | `github.com/gin-contrib/cors v1.7.8` |
| swagger | `github.com/swaggo/echo-swagger v1.0.0` | `github.com/swaggo/gin-swagger v1.6.1`, `github.com/swaggo/files v1.0.1` |
| validation | `gopkg.in/go-playground/validator.v9 v9.28.0` (unchanged) | same |
| store | `github.com/jinzhu/gorm v1.9.8` + `mattn/go-sqlite3 v1.10.0` (cgo) | same |
| go directive | `go 1.18` | `go 1.25.0` |
| module path | `github.com/xesina/golang-echo-realworld-example-app` | `github.com/xesina/golang-gin-realworld-example-app` |

## What the reference does on purpose

Each item was read in the gold diff and then measured on both running binaries inside the agent
image. "Probe" names the recorded request that shows the behaviour on the old build.

| | Old behaviour the gold reproduces | Gold file:line | Gin's own default |
|---|---|---|---|
| C1 | JSON `Content-Type: application/json; charset=UTF-8`, upper-case charset | `utils/render.go:19,32-35` | `charset=utf-8` |
| C2 | a trailing `\n` after every JSON document | `utils/render.go:27` | no newline |
| C3 | every handler and middleware answer goes through that renderer | `utils/render.go:39,44`; `handler/*.go`; `router/middleware/jwt.go:44,54,63` | `c.JSON` |
| C4 | `Vary: Origin` on every non-preflight answer | `router/router.go:23-28` | omitted when all origins are allowed |
| C5 | an unmatched path answers JSON `{"message":"Not Found"}` | `router/router.go:43-46` | `404 page not found`, `text/plain` |
| C6 | an unsupported method answers JSON `{"message":"Method Not Allowed"}` | `router/router.go:43,47-49` | 405 plain text, and the feature is off by default |
| C7 | a trailing slash is served, never redirected | `router/router.go:17,56-67`, wired at `main.go:71` | `301` to the slash-free path |
| C8 | an empty body is not a bind error; the validator decides | `handler/request.go:15-21` | `ShouldBindJSON` returns `EOF` |
| C9 | validator.v9 message text, with no per-engine validator hook | `router/validator.go:21-25` | validator/v10 off `binding` tags |
| C10 | `utils.NewError` without the `*echo.HTTPError` branch | `utils/errors.go:13-17` | - |
| C11 | the JWT middleware keeps the old 401/403 JSON bodies and aborts the chain | `router/middleware/jwt.go:21-25,44,54,63` | - |
| C12 | the optional-auth skipper re-keyed from `c.Path()` to `c.FullPath()` | `handler/routes.go:36-42` | - |
| C13 | `userIDFromToken` yields 0 when the context key is absent | `handler/user.go:249-256` | - |
| C14 | `CGO_ENABLED=1` and `go build -o` so the sqlite3 driver cannot degrade to a stub | `Dockerfile` | a cross compile disables cgo silently |

## Scope boundary - measured gold deviations, never graded (X<n>, not deliverables)

The gold answers differently from the base here. Every one was measured; none is asserted by any
hidden test. The instruction's parity sentence carries three stated exceptions that cover X1-X4 and
X12; the rest are excluded by never sending the request that would expose them.

| | Request | Base (Echo) | Gold (Gin) | How it is kept out of grading |
|---|---|---|---|---|
| X1 | any request with no `Origin` header | `Access-Control-Allow-Origin: *` | header absent | every recorded request sends `Origin`; stated as an exception |
| X2 | `OPTIONS` with no `Origin` | `204` CORS answer | `405` JSON | never sent |
| X3 | a preflight | `Vary: Origin`, `Vary: Access-Control-Request-Method`, `Vary: Access-Control-Request-Headers` | no `Vary` | `cors_preflight` compares only the three `Access-Control-Allow-*` headers plus `Content-Type`/`Content-Length`; stated as an exception |
| X4 | any `405` | no `Allow` | `Allow: GET, POST` etc. | `method_not_allowed` and `json_trailing_newline/method_not_allowed` compare only `Content-Type`, `Content-Length`, `Vary`, `Access-Control-Allow-Origin`; stated as an exception |
| X5 | `DELETE`/`PATCH` on a path inside a group that carries middleware | `401 {"errors":{"body":"missing or malformed jwt"}}` (Echo runs the group's middleware through its catch-all) | `405` JSON | `method_not_allowed` uses `get /api/articles`, `REPORT /api/tags`, `post /api/users`, where base and gold agree |
| X6 | `HEAD /api/articles` | `401`, `Content-Length: 47` | `405`, `Content-Length: 33` | never sent |
| X7 | `GET /api/articles//` | `404` | `200` collection | never sent; only single trailing slashes are probed |
| X8 | a JSON type error | `Unmarshal type error: expected=string, got=number, field=user.username, offset=21` | `json: cannot unmarshal number into Go struct field ...` | never sent; `malformed_json_binding` uses truncated documents, where both print the same text |
| X9 | `Content-Type: text/plain` with a JSON body | `422 {"errors":{"body":"Unsupported Media Type"}}` | `201 Created` | never sent |
| X10 | no `Content-Type` with a JSON body | `422` validation errors | `201 Created` | never sent; every recorded request with a body sends `application/json` |
| X11 | `GET /api/profiles/<name>` with no token | `401` | `200`/`404` profile | never sent without a token; `profile_follow` always carries one |
| X12 | the feed's `articlesCount` | counts the caller's own articles | counts the followed authors' articles | `feed_articles` cuts the body at `,"articlesCount":` and drops `Content-Length`; stated as an exception |
| X13 | `GET /swagger/index.html` | echo-swagger 1.0.0 page | gin-swagger 1.6.1 page | never sent |

Two further exclusions are not framework differences:

- `POST /api/users` with a body that collides on **both** `username` and `email` returns
  `UNIQUE constraint failed: users.email` or `...users.username` depending on which index sqlite
  checks first, and it varies between runs of the **same** binary. `user_registration` therefore
  collides on one column at a time (`register_duplicate_email`, `register_duplicate_username`),
  which is deterministic.
- `Content-Length` is dropped from the compared headers for any answer whose body carries a signed
  token or a timestamp, because the token payload and the fractional seconds vary in length between
  runs. Those bodies are compared with the token and the timestamps reduced to placeholders.

## Hidden tests

`parity/parity_test.go` plus the generated `parity/cases.go` (126 recorded steps: 115 graded, 11
seeding). The suite uses only the standard library, so it does not depend on the submission's
`go.mod` carrying a test framework.

- `TestMain` runs `go build -o <tmp>/app <pkg>` in the module root. `<pkg>` is `.` when the root is a
  main package with non-test sources, otherwise the module's single such package (instruction.md sets
  no layout). A module that does not build fails every group.
- Each of the 7 scenarios starts that program with `ADDR=127.0.0.1:<free port>` in a fresh working
  directory, so every scenario gets a fresh SQLite file, and seeds its state through the API.
- Each graded step asserts the status, an explicit list of header names (the 11 client-relevant
  names, minus the exclusions in the table above) and the exact body bytes recorded from the old
  build.
- `TestMigrationContract` reads `go.mod` and the Go sources: module path, `gin v1.12.0`,
  `gin-contrib/cors v1.7.8`, and no `github.com/labstack/echo` anywhere.
- Nothing imports the submission's packages, so the gold's internal layout
  (`router.New`, `router.RemoveTrailingSlash` wired in `main.go`, `utils.JSON`) is not prescribed.

The reference commit's own test files (`main_test.go`, `router/router_test.go`,
`router/middleware/jwt_test.go`, the rewritten `handler/*_test.go`) are **not** used as hidden
tests: every one of them imports the module's packages and would force the gold's file layout and
exported names, which the instruction deliberately leaves free. They remain in `solution/fix.patch`
and pass on the gold (`go test ./...` offline: `ok` for the root, `handler`, `router`,
`router/middleware`).

## Preconditions measured in the agent image (`--network none`)

| Check | Result |
|---|---|
| base builds offline, cgo sqlite | `go build` exit 0, 29951544 bytes |
| base serves | `GET /api/articles` -> `200`, `application/json; charset=UTF-8`, `Content-Length: 34` |
| base tests offline | `ok .../handler 5.044s`, every other package has no test files |
| gold patch applies | `git apply --binary --whitespace=nowarn` (the command in `solution/solve.sh`) exit 0 |
| gold builds offline, cgo sqlite | `go build` exit 0, 43390568 bytes |
| gold serves | `GET /api/articles` -> `200`, `application/json; charset=UTF-8`, `Content-Length: 34` |
| gold tests offline | `ok` for root, `handler`, `router`, `router/middleware` |
| old app deterministic | two full captures of the old binary, 126/126 steps identical |
| old == gold | 115/115 graded steps identical |
| hidden suite on the gold | 24/24 groups, 119/119 tests, parity package 9.3s |
| hidden suite on the untouched base | 0/24 groups (the base ignores `ADDR` and still requires Echo) |

## Golden trajectory

### S1 - Swap the dependency set offline
Rename the module, require `gin v1.12.0`, `gin-contrib/cors v1.7.8`, `swaggo/gin-swagger v1.6.1`,
`swaggo/files v1.0.1`, raise the go directive, drop `labstack/echo/v4` and `labstack/gommon`, and
rewrite every import path. `go mod tidy` cannot run offline, so `go.mod`/`go.sum` are edited by hand
to match the prefilled cache.

### S2 - One JSON renderer for every answer
`utils/render.go` writes `application/json; charset=UTF-8` and appends `\n`, because Echo's
streaming encoder terminated each document with a newline and spelled the charset in upper case.
`utils.JSON`/`utils.AbortJSON` replace every `c.JSON` in the handlers and the middleware. (C1, C2,
C3; groups `json_content_type`, `json_trailing_newline`.)

### S3 - Framework-level answers stay JSON
`HandleMethodNotAllowed = true` with `NoRoute`/`NoMethod` handlers rendering
`{"message":"Not Found"}` and `{"message":"Method Not Allowed"}`. (C5, C6; groups
`not_found_route`, `method_not_allowed`, `route_case_sensitivity`.)

### S4 - Trailing slashes are rewritten, not redirected
`RedirectTrailingSlash = false` plus `RemoveTrailingSlash`, an `http.Handler` wrapper that strips
the tail before routing, the way Echo's pre-routing middleware did. (C7; group `trailing_slash`.)

### S5 - `Vary: Origin` on every non-preflight answer
gin-contrib/cors omits it when all origins are allowed, so a middleware ahead of it sets the header
for everything that is not a preflight. (C4; groups `cors_simple_requests`, `cors_preflight`.)

### S6 - Binding and validation keep Echo's contract
`bindJSON` short-circuits an empty body so the validator produces the message, and
`router.Validate` calls validator.v9 directly because gin has no per-engine validator hook. (C8,
C9; groups `empty_body_binding`, `malformed_json_binding`, `validation_messages`.)

### S7 - Token handling keeps its statuses and bodies
The JWT middleware aborts with the old 401/403 JSON, the optional-auth skipper reads `c.FullPath()`,
and `userIDFromToken` yields 0 when the key is absent. (C10, C11, C12, C13; groups `missing_token`,
`malformed_token`, `invalid_token`.)

### S8 - The resource surfaces come along unchanged
Users, profiles, articles, tags, comments, favourites and the feed keep their statuses and bodies.
(Groups `user_registration`, `current_user`, `profile_follow`, `article_lifecycle`,
`article_listing`, `tags`, `comments`, `favorites`, `feed_articles`.)

### S9 - The program takes its address from the environment
`listenAddr()` reads `ADDR` and otherwise uses `0.0.0.0:8585`, exactly as the instruction states, and
`http.ListenAndServe` serves `RemoveTrailingSlash(engine)`. The base hard-codes `127.0.0.1:8585`,
which is unreachable from outside a container. This is the only interface the hidden suite needs.

### S10 - Build files follow the rename
`Dockerfile` moves to `CGO_ENABLED=1` with `go build -o` (a cross compile disables cgo and swaps the
sqlite3 driver for a stub that fails at run time), and the `Makefile` and image names follow the new
binary name. (C14.)

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | Every JSON answer carries the content type the old build sent, byte for byte | test group `json_content_type` |
| D2 | Every JSON document ends the way the old build ended it, on success and on every error status | test group `json_trailing_newline` |
| D3 | An unmatched path answers with the old build’s status, content type and body | test group `not_found_route` |
| D4 | A method the route does not support answers with the old build’s status, content type and body | test group `method_not_allowed` |
| D5 | A path with a trailing slash is answered the way the old build answered it, not redirected | test group `trailing_slash` |
| D6 | Paths in the wrong case are matched the way the old build matched them | test group `route_case_sensitivity` |
| D7 | A cross-origin request that is not a preflight gets the old build’s cross-origin headers | test group `cors_simple_requests` |
| D8 | A preflight gets the old build’s allow-origin, allow-headers and allow-methods values and its empty body | test group `cors_preflight` |
| D9 | A request with an empty body produces the old build’s status and body on every endpoint that reads one | test group `empty_body_binding` |
| D10 | A request whose body is not complete JSON produces the old build’s status and message | test group `malformed_json_binding` |
| D11 | A body that fails validation produces the old build’s status and its exact message text | test group `validation_messages` |
| D12 | A protected endpoint without a token answers with the old build’s status and body | test group `missing_token` |
| D13 | An authorization header the old build could not read produces its status and body | test group `malformed_token` |
| D14 | A token the old build rejected produces its status and body | test group `invalid_token` |
| D15 | Registering, duplicate registration and logging in keep their statuses and bodies | test group `user_registration` |
| D16 | Reading and updating the current user keeps its statuses and bodies | test group `current_user` |
| D17 | Reading a profile, following and unfollowing keep their statuses and bodies | test group `profile_follow` |
| D18 | Creating, reading, updating and deleting an article keeps its statuses and bodies | test group `article_lifecycle` |
| D19 | Listing articles, filtering them and unparsable paging keep their statuses and bodies | test group `article_listing` |
| D20 | The tag list keeps its status and body | test group `tags` |
| D21 | Adding, listing and deleting comments keeps their statuses and bodies | test group `comments` |
| D22 | Favouriting and unfavouriting keeps their statuses and bodies | test group `favorites` |
| D23 | The feed returns the followed authors’ articles with the old build’s body for the articles themselves | test group `feed_articles` |
| D24 | The target framework is really used at the stated versions, the module is renamed and the old framework is gone | test group `migration_contract` |

## Judge gate correction (2026-11-01)
The 3-run real-judge gate on the gold (gpt-5.6-sol) answered no on CQ-05 in all three runs, and on TS-03 and CQ-03 in
one run each. Each answer was traced to the gold, and the gold was corrected; no test, criterion or expected answer
changed.
- CQ-05 named `// TODO: err check` in `db/db.go`. That TODO is the original's own doc comment `//TODO: err check`;
  the reference only let gofmt insert a space, which put the line into the diff. The gold now keeps the original line,
  so `db/db.go` changes only by the module rename.
- TS-03 named the extra `HOST`/`PORT` lookup. The instruction says the program serves on `ADDR` when it is set and on
  `0.0.0.0:8585` otherwise; with `PORT` set the reference served elsewhere. `listenAddr()` now does exactly what the
  instruction says, and `main_test.go` checks those two cases.
- CQ-03 named `log.Printf("listening on %s", addr)` in `main.go`, console output the original does not write. Removed;
  no test reads it.
- The reference commit's `post-migration-fixes.patch` (1427 lines, a list of fixes written as a patch) is dropped, as
  planned above for the first check that objected to it: it was the second place the judge saw both lines.
Rebuild: check out the reference commit in the fork, apply these four changes, commit, and run
`git diff --binary e578590b51e93440c5bdfdb5a98578679c0ee383..HEAD -- . ':(exclude).github'`.
The corrected tree builds, `go vet` is clean and `go test` passes.
- The re-run gate then answered no on TS-02 in one of three runs, reading "an empty body" as including an empty chunked
  body. The Echo build's binder (echo v4.1.16 `DefaultBinder.Bind`) returns early only when `req.ContentLength == 0`,
  exactly as the gold's `bindJSON` does; an empty chunked body was a binding error there too. TS-02 now names that rule.
- A further run answered no on IF-07 twice because the criterion pointed at "the versions the instructions list" and the
  judge does not see the instruction. IF-01, IF-05, IF-07 and IF-09 now name the facts instruction.md states (Gin and
  gin-contrib/cors as the stack, gin v1.12.0 and cors v1.7.8, Echo gone from go.mod and imports, the renamed module path).

## Grader robustness (2026-11-01, QC-25)
Two changes to the verifier; no graded case, expected answer or group changes.
- `tests/test_outputs.py`: a failed measurement is stored and re-raised for every later group, so a broken run costs one
  suite run instead of one per group.
- `go test` now runs with `-timeout` (`tests/config.json` `test_timeout_seconds` = 600): a hanging test binary is failed
  inside the 1800 s suite budget and the tests that already finished keep their outcomes. The suite takes about 45 s.
