# Upgrade restify's formidable, mime and pino dependencies

You maintain restify, checked out at `/workspace` (restify 12.0.0, CommonJS, Node 22). Its production dependencies still pin formidable 1.2.6, mime 3.0.0 and pino 8.21.0. Move restify onto formidable 3.5.4, mime 4.1.1 and pino 10.4.0 without changing what restify does for its users, apart from the changes listed below that the new libraries legitimately bring.

There is no network access. npm is configured to work offline from a local cache that holds the base dependency closure and the closures of formidable 3.5.4, mime 4.1.1 and pino 10.4.0, so `npm install formidable@3.5.4` and `npm install mime@4.1.1` work, and nothing else does. `npm install pino@10.4.0` stops with `ENOTCACHED`, because the cache holds the tarballs but not the registry metadata of the dependencies pino shares with the base tree, such as `atomic-sleep`. Set pino's version in `package.json` and write its entries in `package-lock.json` yourself; `npm ci --offline` then installs them from the lock.

## Done means

- `npm ci --offline` succeeds from the `package-lock.json` you leave in `/workspace` (the checkout has no git history, so nothing needs committing), and `require('./lib')` loads under the installed Node.
- `package.json` lists formidable, mime and pino under `dependencies` with ranges whose lowest version is the target version: `^3.5.4`, `^4.1.1` and `^10.4.0`, the way restify declares its other dependencies, or the exact versions.
- restify's production dependency closure in `package-lock.json` resolves exactly formidable 3.5.4, mime 4.1.1 and pino 10.4.0, locked at `node_modules/formidable`, `node_modules/mime` and `node_modules/pino`, and locks no other production copy of formidable, mime or pino. Copies that development dependencies nest for their own use are not part of that closure and may stay.
- Code under `lib/` resolves formidable, mime and pino from restify's own top-level `node_modules`.
- The existing nodeunit suite (`test/*.test.js`) and mocha suite (`test/plugins/*.test.js`) pass. Run them the way `make test` does.
- restify works the way an npm consumer runs it: packed with `npm pack` and installed with its production dependencies only.

## Public contract that must hold

- `req.params` and `req.body` produced by the multipart parser (through `bodyParser` or `multipartBodyParser`) keep their base shapes: a field sent once is a string, and a field sent several times has the same cardinality and value it had at base. `mapParams`, `mapFiles`, `overrideParams`, `multiples`, `keepExtensions`, `uploadDir`, `hash`, `maxFieldsSize`, `maxFileSize`, `multipartHandler` and `multipartFileHandler` keep their meaning and their names; do not change the plugin's public options.
- Each `req.files` entry exposes `originalFilename`, `mimetype`, `size` and `filepath`, with the uploaded content readable at `filepath`. An entry is a single object unless `multiples` is on and several files were sent under the same field name, as at base. Multipart bodies that restify accepted at base are still accepted.
- Parts handed to `multipartHandler` and `multipartFileHandler` carry a `filename` property holding the part's original file name, as they did at base.
- Content-Type values that restify derives from file names or extensions (`serveStatic`, response formatting and formatter selection, `req.accepts`, `req.is`, `acceptParser`) are computed as before, but follow mime 4.1.1's type table wherever it differs from mime 3.0.0's.
- `auditLogger` lines keep the same fields and values as at base.

## Constraints

- Change only `lib/`, `package.json`, `package-lock.json` and files under `docs/`. Keep the package CommonJS (no `"type": "module"`).
- Do not edit, skip, add or delete anything under `test/`, and do not change the `test` script, the `Makefile`, or add mocha or nodeunit configuration, `--require` hooks or `.npmrc` node options.
- `package.json` must declare no `overrides` and no `npm:` alias in any of `dependencies`, `devDependencies`, `optionalDependencies` or `peerDependencies`.
- The old library versions must be gone from restify's own code paths: no vendored copies of formidable, mime or pino code under `lib/` (formidable's `MultipartParser`, for example), and no copy of mime's type tables (the grader counts the media-type strings such as `'text/html'` written in `lib/` files and rejects more than 100).
- No file under `lib/` may name a `node_modules/` path, so nothing in `lib/` loads a copy of mime or formidable that a development dependency nests.
- restify must not start child processes, worker threads or cluster workers, or relay requests to another process: no file under `lib/` may load `child_process`, `cluster` or `worker_threads`.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove formidable 1, mime 3 and pino 8 from `package.json` and from the production entries of `package-lock.json`.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Lock the target dependencies at exactly the versions given above.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never block on asynchronous work or bridge event loops in request paths.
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

The grade blends automated checks (80%) with an LLM rubric (20%). The automated checks are 60 equally weighted groups, each probing the packed and installed restify over HTTP: multipart `req.params` and `req.body`, `req.files` entries, the parts handed to the multipart handlers, mime-derived Content-Type values at restify's call sites, the type-table changes mime 4.1.1 brings, formatter selection, and `auditLogger` lines. A `package.json` still on formidable 1, mime 3 and pino 8 scores 0 overall. Each of these fails every automated group, which leaves only the rubric's 20%: a lockfile that does not install offline or does not resolve exactly the target versions, an alias, override, vendored copy, nested-copy load or child process that the constraints forbid, or any failing test of the existing nodeunit or mocha suite. The suites run with `TEST_SKIP_IP_V6=1`, restify's own switch for hosts without IPv6, which leaves out the IPv6 server test, and the timing-sensitive `RequestCloseError` metrics test runs but does not gate.
