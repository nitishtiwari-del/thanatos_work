# Migrate the RealWorld API from Echo to Gin

`/workspace` holds a Go implementation of the RealWorld API (module `github.com/xesina/golang-echo-realworld-example-app`) whose HTTP layer runs on Echo v4. Move it to `github.com/gin-gonic/gin` at exactly `v1.12.0` with `github.com/gin-contrib/cors` at exactly `v1.7.8`, and rename the module to `github.com/xesina/golang-gin-realworld-example-app`. Remove `github.com/labstack/echo/v4` from `go.mod` and every import of it from the Go sources. Storage stays GORM over the SQLite file the application already opens in its working directory, and the swagger documents stay served.

There is no network (`GOPROXY=off`); the module cache at `/go/pkg/mod` holds every package you can use, so `go mod tidy` and `go get` will fail and `go.mod` and `go.sum` have to be edited by hand. The Go toolchain in the image is fixed, so do not ask `go.mod` for a different one, and do not add a `go.work` file.

Clients must not be able to tell that the framework changed. For every request, the status, client-relevant headers and body bytes must be what the Echo build returns, including behaviour that came from Echo's defaults, its configuration and its middleware rather than from this repository's handlers. That covers registering and logging in, reading and updating the current user, profiles and following, the article lifecycle, listing and filtering articles, tags, comments, favourites and the feed; what an empty, malformed or invalid request body or token produces; and the answers the framework itself produces when a path or a method does not match, together with cross-origin answers.

Three kinds of difference are not held against you: values that necessarily change from run to run, which are identifiers, timestamps and signed tokens, and the byte count of bodies that contain them; the number the article feed reports next to its articles; and what the service answers to a request that does not ask for cross-origin access, together with the headers a server adds of its own accord when negotiating cross-origin access or when refusing a method it does not support.

Building the module must produce a program that serves the API on the address in the `ADDR` environment variable when it is set, and on `0.0.0.0:8585` otherwise. That program is the whole interface the grading suite uses: it builds the module, starts the program on an address of its own choosing and drives it over HTTP, so no package layout, file layout or exported name inside the module is prescribed.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions given above.
- Update build, container and deployment files so they start the application on the new stack.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- When tests fail, fix the code rather than the tests.
- Work offline using only the local package cache; never download packages or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

A hidden suite drives the built program over HTTP against a database it seeds through the API itself, with the repository's own test files removed. The score is 0.8 x the share of 24 test groups that pass completely, plus 0.2 x a code-review judge. A workspace still on Echo scores 0.
