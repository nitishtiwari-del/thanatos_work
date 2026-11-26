# Migrate LibreCrawl from Flask to FastAPI

The repository in `/workspace` is **LibreCrawl**, a desktop SEO spider: a Flask 2.3 web layer
(`main.py`) in front of a threaded crawler engine (`src/`), a Jinja front end (`web/`) and a SQLite
store for accounts and saved crawls. Port the web layer to **FastAPI** served by **uvicorn**, keeping
everything a browser, the bundled JavaScript and the crawler engine can observe exactly as it is
today. The crawler engine itself is not part of the migration; it must keep working untouched.

Work offline. Every dependency you need, current and target, is already in the local wheelhouse at
`/opt/wheelhouse` and `pip` is configured to use only that (`PIP_NO_INDEX=1`). Do not try to download
anything, and do not reach the network at run time except for `127.0.0.1`.

## Target stack

`requirements.txt` is the only dependency manifest. The four Flask-era entries go away and four
FastAPI-era ones take their place; the crawler's own dependencies (`requests`, `beautifulsoup4`,
`urllib3`, `playwright`, `nest-asyncio`, `psutil`, `bcrypt`, `markdown`, `python-dotenv`) stay
exactly as they are, pins included.

- `requirements.txt` must declare `fastapi`, `uvicorn[standard]`, `jinja2` and `itsdangerous`, and must remove `flask`, `flask-compress` and `waitress` while keeping every other dependency it already lists.
- No module under `main.py` or `src/` may import `flask`, `flask_compress` or `waitress` afterwards, and no `@app.route` decorator may remain anywhere.
- `main.py` must keep its `main()` entry point, must serve the application with `uvicorn.run(...)` and must keep listening on port `5000`.
- The `Dockerfile` and `docker-compose.yml` must drop the `FLASK_APP` environment variable, and `start-librecrawl.sh` and `start-librecrawl.bat` must probe for `fastapi` instead of `flask`.
- Importing `main` must leave `nest_asyncio.apply` as a no-op that accepts any arguments and returns `None`, because the crawler calls it and its process-global `asyncio.Task` patch breaks an ASGI server's threadpool.

## The application object and the names around it

`main` keeps its flat, module-level shape. `main.app` becomes a `fastapi.FastAPI` instance with
signed-cookie sessions (`SessionMiddleware`, secret from `SECRET_KEY`) and response compression
(`GZipMiddleware`), `web/static` mounted at `/static` under the name `static`, and Jinja templates
loaded from `web/templates`. Shutdown still runs through `save_all_active_crawls()`.

These module-level names are part of the contract and are read, called or replaced from outside the
request path, so they must stay importable from `main` with their current signatures:

```text
app, lifespan, save_all_active_crawls, recover_crashed_crawls, cleanup_old_instances,
start_cleanup_thread, crawler_instances, instances_lock, get_or_create_crawler,
get_session_settings, AuthRequired, require_login, get_client_ip, json_response, _arg_int,
generate_random_password, auto_login_local_mode, skip_auth_login,
issue_matches_exclusion, filter_issues_by_exclusion_patterns, get_exclusion_patterns,
generate_csv_export, generate_json_export, generate_xml_export,
generate_links_csv_export, generate_links_json_export,
generate_issues_csv_export, generate_issues_json_export, _format_csv_value,
_stream_urls_csv, _stream_urls_json, _stream_urls_xml,
_stream_links_csv, _stream_links_json, _stream_issues_csv, _stream_issues_json,
LOCAL_MODE, DISABLE_REGISTER, DISABLE_GUEST, DEMO_MODE, SKIP_AUTH,
get_guest_crawls_last_24h, log_guest_crawl, send_verification_email, send_welcome_email,
create_user, authenticate_user, verify_token, get_user_by_email
```

`crawler_instances` stays a plain dict keyed by the session's `session_id`, whose values are dicts
with the keys `crawler`, `settings` and `last_accessed` (a `datetime`), guarded by
`instances_lock`; `cleanup_old_instances()` still drops entries idle for more than an hour.
`AuthRequired(is_api)` stays the exception the login dependency raises, carrying `is_api`.
The five feature flags stay module-level globals that every handler reads **at request time**, so
flipping one changes behaviour without re-importing the module.

- Every route must keep its path, its HTTP methods and its `name=`, because the Jinja templates resolve those names through `url_for`; the static mount must stay named `static`.
- `/api/crawls/list` and `/api/crawls/stats` must keep resolving ahead of the parameterised `/api/crawls/{crawl_id}` route.

## Wire contract

Responses stay byte-compatible with what Flask produced, with the framework's own error bodies where
Flask had none.

- JSON bodies must stay compact (no spaces after separators, no trailing newline) and responses larger than 500 bytes must still be gzip-compressed when the client asks for it.
- Unknown paths must answer `404 {"detail":"Not Found"}` and a wrong method `405 {"detail":"Method Not Allowed"}`; redirects to the login page or to `/` must keep using status `302`.
- Sessions must be signed cookies named `session` carrying base64-encoded JSON, `HttpOnly`, scoped to `/` and valid for 31 days; each session must keep its own crawler and settings instance in `crawler_instances`.
- The login gate must run before any request body or path parameter is read, and must answer `401 {"success":false,"error":"Authentication required"}` for `/api/...` paths and a `302` redirect to the login page for everything else.
- Integer query parameters must keep Flask's lenient parsing: `_arg_int(request, name, default)` must return the default whenever the value is missing, empty or unparsable, never a validation error.
- `crawl_id` must stay a typed integer path parameter, so an unparsable id must produce the framework's `422` body with `type` `int_parsing` and `loc` `["path","crawl_id"]`.

## Endpoint behaviour

Authentication and accounts:

- `GET /login`, `GET /register` and `GET /verify` must keep rendering `login.html`, `register.html` and `verification_result.html` from `web/templates`, and must stay reachable without a session.
- `POST /api/register` must keep answering `200` with a `{"success", "message"}` body for every outcome, including its validation messages and the disabled-registration refusal.
- `POST /api/login` must keep its credential checks and, on success, must store `user_id`, `username` and `tier` in the session; under `SKIP_AUTH` it must accept any username of 1 to 50 characters with no password.
- `POST /api/guest-login` must keep writing `user_id = None`, `username = "Guest"` and `tier = "guest"` into the session, so a guest still counts as logged in.
- `POST /api/logout` must clear the whole session, and `GET /api/user/info` must keep reporting `crawls_today` and `crawls_remaining` (three minus today's crawls for a guest, `-1` for an account).

Crawling:

- `POST /api/start_crawl` must keep requiring a `url`, must apply the stored settings before starting, must enforce the three-crawl guest budget per client address and must remember the new `crawl_id` in the session.
- `/api/stop_crawl`, `/api/pause_crawl`, `/api/resume_crawl` and `/api/update_crawler_settings` must keep returning the crawler's own success flag and message, and must report an exception as `{"success": false, "error": ...}`.
- `GET /api/crawl_status` must keep returning a full snapshot carrying `urls`, `links` and `issues` next to the status block, and must drop those three arrays when `stats_only` is set.
- With `since_seq` the status endpoint must switch to the event feed and add `reset`, `epoch`, `latest_seq` and `events`, replaying from zero whenever the client's epoch is stale.

Settings, history and diagnostics:

- `/api/get_settings`, `/api/save_settings` and `/api/reset_settings` must keep the `{"success", "settings"}` and `{"success", "message"}` envelopes and must keep filtering writes through the session tier.
- The issue-exclusion helpers must keep matching on the URL path alone, must keep ignoring blank and `#`-commented patterns, and `POST /api/filter_issues` must keep applying the stored patterns.
- `GET /api/crawls/list` must keep its `limit`, `offset` and `status` parameters and its `{"success", "crawls", "total"}` envelope, and `GET /api/crawls/stats` must keep reporting `total_crawls`, `by_status` and `database_size_mb`.
- The per-crawl routes must keep answering `404 Crawl not found` for a missing crawl and `403 Unauthorized` when a signed-in account does not own it, and must keep `load`, `resume`, `delete` and `archive` on their current methods.
- `GET /api/visualization_data` must keep building `node-<n>` and `edge-<source>-<target>` graph entries capped at 500 pages, and the memory endpoints must keep truncating session ids to their first eight characters.

Exports:

- `POST /api/export_data` must keep answering `200` with `success: false` when there is nothing to export, and must keep producing CSV, JSON and XML alongside the `issues_detected` and `links_detailed` companion files.
- `GET /api/export_stream` must keep streaming the download with its `Content-Disposition` filename, must answer `400 No fields selected` when `fields` leaves no identifier-like name, and must answer `404 No data to export` for an empty URL export.
- The export formatters must keep their exact output: `\r\n` CSV rows, the summarised list and dict columns, `Yes`/`No` internality, `Not crawled` for a null link status, and the indented JSON and XML documents.

Engine:

- The crawler under `src/` must keep behaving as it does today: cross-domain redirect handling, the external-image rules, asynchronous sitemap discovery, the max-URL budget and the ordering guarantees of the event journal must all survive unchanged.

Port the repository's own tests in `tests/` to the new stack and keep them meaningful. Do not
special-case test inputs, and do not weaken a check to make it pass.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions given above.
- Update build, container and deployment files so they start the application on the new stack.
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
- Use FastAPI and Starlette primitives directly; do not add a Flask compatibility shim or re-implement Flask's request and response objects.
- Keep the crawler's long-running work on its background threads; never block the event loop waiting for a crawl.
- Keep the login check centralised in one reusable dependency and one exception handler instead of repeating it in every route.

## Scoring

Hidden behaviour tests are grouped into 98 equally weighted groups; a group passes only when every
test in it passes (`test_outputs` = passed groups / 98). An LLM judge scores code-quality and process
criteria (`judge`). Reward = 0.8 x `test_outputs` + 0.2 x `judge`. A workspace that still depends on
Flask scores 0.
