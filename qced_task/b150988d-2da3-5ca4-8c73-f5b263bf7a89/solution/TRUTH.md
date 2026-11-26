# TRUTH — LibreCrawl, Flask to FastAPI

Private notes for the grader. The agent never sees this file.

## Provenance

| | |
|---|---|
| Fork | [Zahgon/LibreCrawl](https://github.com/Zahgon/LibreCrawl) |
| Parent | [PhialsBasement/LibreCrawl](https://github.com/PhialsBasement/LibreCrawl) |
| Base commit | `3c710d8ac8fca784e935a6de693af30e427cc899` — Fix: response time included the JS render wait (#93, #94) (2026-08-19T09:34:14+10:00) |
| Reference commit | `5c3b8d9698d72f8bbf6addc64d83e6b09c74d8d1` — Migrated from Flask to FastApi (2026-09-02T17:43:48+05:30) |
| Ahead commits | 1 (`5c3b8d9698d7`, author Abhay-eth) |
| Patch | 6 files changed, 1802 insertions(+), 1785 deletions(-) |
| Upstream ahead of base | 8 commits (not part of the task) |

`solution/fix.patch` is the squashed `git diff base..reference`. The single ahead commit is the whole
migration; no unrelated work is mixed in.

## Files the reference changes

| File | Lines |
|---|---|
| `Dockerfile` | +1 / -2 |
| `docker-compose.yml` | +0 / -1 |
| `main.py` | +1793 / -1775 |
| `requirements.txt` | +4 / -3 |
| `start-librecrawl.bat` | +1 / -1 |
| `start-librecrawl.sh` | +3 / -3 |

`src/`, `web/` and `tests/` are untouched by the reference: the migration is confined to the web
layer, the dependency manifest and the launchers. That is the main reason the behaviour surface is so
large — every route, export and session rule has to come across unchanged.

## What the reference does

**Dependency swap.** `flask==2.3.3`, `flask-compress` and `waitress` are replaced by `fastapi`,
`uvicorn[standard]`, `jinja2` and `itsdangerous` (the last two were transitive Flask dependencies and
become direct ones). Every crawler dependency keeps its existing pin.

**Application object.** `Flask(__name__, template_folder='web/templates', static_folder='web/static')`
becomes `FastAPI(lifespan=lifespan)` plus `SessionMiddleware` (secret from `SECRET_KEY`, 31-day
`max_age`), `GZipMiddleware(minimum_size=500)` in place of `Compress(app)`, an explicit
`app.mount('/static', StaticFiles(directory='web/static'), name='static')` and
`Jinja2Templates(directory='web/templates')`.

**Session store.** Flask's server-side session becomes Starlette's signed cookie. The payload keys are
unchanged (`user_id`, `username`, `tier`, `session_id`, `current_crawl_id`), which is what keeps the
per-session crawler registry working.

**Login gate.** `@login_required` becomes the `require_login` dependency, which raises
`AuthRequired(is_api)`; a registered exception handler turns that into the JSON 401 for `/api/...`
and a 302 to `login_page` otherwise. Because it is a dependency it runs before body parsing, which
preserves the Flask ordering.

**Request helpers.** `jsonify` becomes `json_response()` (`JSONResponse(jsonable_encoder(...))`, which
keeps the compact separators), and `request.args.get(name, default, type=int)` becomes `_arg_int()`,
which swallows unparsable values instead of letting FastAPI raise 422. Bodies are read with
`await request.json()` inside the existing `try/except` blocks, so malformed JSON still surfaces as
`{"success": false, "error": ...}` rather than a 422.

**Responses.** `Response`/`send_file` streaming becomes `StreamingResponse`, `redirect(url_for(...))`
becomes `RedirectResponse(str(request.url_for(...)), status_code=302)`, and `render_template` becomes
`templates.TemplateResponse(request, name, ctx)`. Every route keeps an explicit `name=` so the
templates' `url_for` calls still resolve.

**Shutdown.** The `atexit`/`waitress` shutdown path becomes an `asynccontextmanager` lifespan that
calls `save_all_active_crawls()` after `yield`. `main()` ends in
`uvicorn.run(app, host='0.0.0.0', port=5000, loop='asyncio')` — `loop='asyncio'` matters because
`nest_asyncio` cannot patch uvloop.

**nest_asyncio shim.** `WebCrawler.__init__` calls `nest_asyncio.apply()`, whose process-global
`asyncio.Task` patch makes `current_task()` return `None` and breaks anyio's threadpool under an ASGI
server. The reference neutralises it at import time (`nest_asyncio.apply = lambda *a, **k: None`)
before importing `src.crawler`. Harmless under Flask's synchronous WSGI, mandatory here.

**Launchers.** `FLASK_APP` is dropped from the Dockerfile and the compose file; the shell and batch
launchers probe for `fastapi` instead of `flask`.

## How verification works

The hidden suite is a purpose-built pytest tree at `tests/` (the repository ships no pytest suite of
its own; its `tests/fixture_tests.py` and `tests/crawl_harness.py` are plain scripts). It replaces the
workspace `tests/` directory and drives `main.app` through `fastapi.testclient.TestClient`.

- **25 groups, 550 test node ids, 780 collected tests** (parametrisation expands the node ids).
- `tests/test_crawler_core.py` ports every deterministic test from the repository's own
  `tests/fixture_tests.py`, running `WebCrawler` against `http.server` fixtures on `127.0.0.1`. The
  JavaScript-rendering test is deliberately left out: it needs a Playwright browser binary that the
  offline image does not carry, and a skipped test would fail its group.
- Test env: `SECRET_KEY` (so signed cookies verify across the run), the five feature flags pinned to
  `false`, and empty `SMTP_USER`/`SMTP_PASSWORD` so `send_verification_email` short-circuits without
  touching the network.
- Absent rule: `flask` still in `requirements.txt`, or `main.py` still importing `flask`, scores
  exactly 0 with the judge skipped. The base commit trips both.
- Expected: **oracle 1.0, nop 0.0**. Full suite runtime on the reference is ~85 s, well inside the
  900 s budget; `test_crawler_core.py` accounts for ~35 s of it.

## Pitfalls an agent is likely to hit

1. **Typing `since_seq`, `limit` or `offset` as `int | None`.** FastAPI then answers 422 for
   `?since_seq=abc`, where Flask returned the default. `_arg_int` exists for exactly this.
2. **Registering `/api/crawls/{crawl_id}` before `/api/crawls/list`.** Starlette matches in
   declaration order, so the literal routes must come first or they answer 422.
3. **Letting the dependency read the body.** Validating a Pydantic body model on a protected route
   moves the 401 behind a 422 and breaks the auth-before-validation ordering.
4. **Using `jsonify`-style `json.dumps(indent=...)` or `Response(...)` defaults.** `JSONResponse`
   already emits compact separators and no trailing newline; both are asserted byte-for-byte.
5. **Dropping `name=` from the routes.** The Jinja templates call `url_for`, and `request.url_for`
   raises without the names.
6. **Forgetting the nest_asyncio shim.** The app imports fine and then fails the first request that
   touches a threadpool.
7. **Returning 404/400 where the original returned 200 with `success: false`.** `/api/export_data`
   reports "No data to export" as a 200 body; `/api/export_stream` uses real 404/400. They differ.
8. **"Fixing" the guest session.** `guest-login` writes `user_id = None` on purpose; the gate keys on
   the key being present, not truthy. Likewise the ownership check is skipped when `user_id` is falsy.
9. **Rewriting the export formatters.** The CSV terminator, the `"n tags"`/`"n images"` summaries, the
   `Yes`/`No` internality and the difference between the buffered and streamed JSON/XML documents are
   all pinned.
10. **Switching uvicorn to uvloop.** `uvicorn[standard]` defaults to uvloop, which `nest_asyncio`
    cannot patch; the reference passes `loop='asyncio'`.

## Deliverables

| # | Deliverable | Graded by |
|---|---|---|
| D1 | The application runs on FastAPI with an ASGI server and no Flask, flask-compress or waitress left anywhere | test group `migration_contract` (19 tests) |
| D2 | Every route keeps its path, methods and name, the static mount and templates stay wired, and shutdown still saves active crawls | test group `app_wiring` (11 tests) |
| D3 | The login, register and verification pages render and redirect as before | test group `auth_pages` (16 tests) |
| D4 | Registration keeps its validation messages, duplicate handling and disabled-registration refusal | test group `auth_register` (12 tests) |
| D5 | Login keeps its credential checks, session payload and skip-auth mode | test group `auth_login` (20 tests) |
| D6 | Guest login keeps its account-less session and its disabled gate | test group `auth_guest` (12 tests) |
| D7 | Logout clears the session and the user-info endpoint keeps reporting the crawl budget | test group `auth_logout_userinfo` (15 tests) |
| D8 | The login gate answers JSON for the API and a redirect for pages, before any body or path parsing | test group `authorization_gate` (16 tests) |
| D9 | Signed-cookie sessions, per-session crawler instances and idle-instance reaping are preserved | test group `session_semantics` (17 tests) |
| D10 | Compact JSON, framework error bodies, 302 redirects and gzip compression are preserved | test group `json_envelope` (15 tests) |
| D11 | Integer query parameters keep the lenient fall-back-to-default parsing | test group `query_int_parsing` (14 tests) |
| D12 | The crawl id stays a typed path parameter and the literal crawl routes keep winning | test group `path_param_validation` (14 tests) |
| D13 | Starting a crawl keeps its URL requirement, settings application, guest budget and demo caps | test group `crawl_start` (19 tests) |
| D14 | Stop, pause, resume and crawler-settings updates keep their envelopes and error reporting | test group `crawl_lifecycle` (12 tests) |
| D15 | The status snapshot and the stats-only probe keep their shapes, filtering and backfills | test group `crawl_status_snapshot` (18 tests) |
| D16 | The incremental event feed keeps its cursor, epoch reset and issue filtering | test group `crawl_status_events` (12 tests) |
| D17 | Reading, saving and resetting settings keep their envelopes and the tier filter | test group `settings_api` (23 tests) |
| D18 | The issue-exclusion matcher, filter and endpoint keep their semantics | test group `issue_exclusion` (22 tests) |
| D19 | The crawl history listing and statistics keep their paging, filtering and totals | test group `crawls_history` (21 tests) |
| D20 | Reading, loading, resuming, deleting and archiving a crawl keep their status codes and ownership rules | test group `crawls_item` (32 tests) |
| D21 | The inline export keeps its formats, companion files, backfills and refusals | test group `export_data_api` (51 tests) |
| D22 | The streaming export keeps its media types, filenames, field sanitisation and refusals | test group `export_stream_api` (43 tests) |
| D23 | Every export formatter keeps its exact byte-level output | test group `export_formatters` (55 tests) |
| D24 | The graph feed, the memory endpoints and client-address resolution are preserved | test group `diagnostics` (41 tests) |
| D25 | The crawler engine keeps its redirect, image, sitemap, budget and event-journal behaviour | test group `crawler_core` (20 tests) |
| D26 | FastAPI is used idiomatically without changing the public contract | judge criterion `TS-01` |
| D27 | The threaded crawler is not awaited on the event loop | judge criterion `TS-02` |
| D28 | Session and authentication handling stays centralised | judge criterion `TS-03` |
| D29 | Every CSV export still terminates its rows with a carriage return and line feed | test group `strict_csv_row_terminator` (2 tests) |
| D30 | The analytics column keeps its fixed vendor order and its blank form | test group `strict_csv_analytics_order` (3 tests) |
| D31 | Link counters keep their spelled-out suffix even when the count is zero | test group `strict_csv_link_counters` (2 tests) |
| D32 | Heading columns keep the three-item cut and the ellipsis rule | test group `strict_csv_heading_truncation` (3 tests) |
| D33 | The in-memory JSON export keeps its key order, its indentation and its counts | test group `strict_json_export_envelope` (3 tests) |
| D34 | The in-memory JSON export keeps complex values intact and backfills the rest | test group `strict_json_export_fidelity` (3 tests) |
| D35 | The in-memory XML export stays declaration-free and unindented | test group `strict_xml_export_shape` (1 test) |
| D36 | The in-memory XML export escapes markup and stringifies every field | test group `strict_xml_export_escaping` (2 tests) |
| D37 | The in-memory links export stays a raw indented dump of the rows it was given | test group `strict_links_json_passthrough` (2 tests) |
| D38 | The in-memory issues export keeps its per-url grouping and its two counts | test group `strict_issues_json_grouping` (3 tests) |
| D39 | The shared CSV value formatter keeps every branch of its cascade | test group `strict_value_formatter_matrix` (1 test) |
| D40 | The shared CSV value formatter returns unknown scalars untouched | test group `strict_value_formatter_passthrough` (2 tests) |
| D41 | The streaming CSV export still yields one chunk for the header and one per row | test group `strict_stream_csv_chunking` (3 tests) |
| D42 | The streaming JSON export is byte-exact down to its line breaks | test group `strict_stream_json_envelope` (2 tests) |
| D43 | Streamed JSON rows stay four-space indented compact objects with no trailing comma | test group `strict_stream_json_items` (3 tests) |
| D44 | The streaming XML export keeps its declaration and its two-space indentation | test group `strict_stream_xml_shape` (1 test) |
| D45 | The streaming XML export stays deliberately different from the in-memory one | test group `strict_stream_xml_divergence` (1 test) |
| D46 | The streaming links export normalises every row unlike the in-memory dump | test group `strict_stream_links_normalisation` (2 tests) |
| D47 | The streaming issues export stays flat where the in-memory one groups | test group `strict_stream_issues_flat` (2 tests) |
| D48 | Every streaming helper stays a lazy generator function | test group `strict_stream_laziness` (2 tests) |
| D49 | The inline export refuses with a two hundred envelope, never a not-found | test group `strict_export_refusal_status` (3 tests) |
| D50 | A malformed or missing inline export body is reported inside the envelope | test group `strict_export_body_errors` (2 tests) |
| D51 | Companion export files keep the issues, links, regular order and their shape | test group `strict_export_companion_order` (3 tests) |
| D52 | The inline export refuses unknown formats for url rows but falls back for the companions | test group `strict_export_format_fallbacks` (4 tests) |
| D53 | The inline export reports the issues refusal before the links refusal | test group `strict_export_refusal_precedence` (3 tests) |
| D54 | The inline export backfills link statuses from the url rows it was given | test group `strict_export_status_backfill` (2 tests) |
| D55 | The streaming export refuses an empty url set with a not-found envelope | test group `strict_stream_not_found` (2 tests) |
| D56 | The streaming export keeps its alphanumeric-and-underscore field sanitiser | test group `strict_stream_field_sanitiser` (3 tests) |
| D57 | The link and issue families of the streaming export never refuse on empty data | test group `strict_stream_family_refusals` (3 tests) |
| D58 | An unknown streaming format falls back to CSV for every family | test group `strict_stream_format_fallback` (4 tests) |
| D59 | The exclusion matcher still decides on the url path alone | test group `strict_exclusion_matcher` (2 tests) |
| D60 | The exclusion filter returns the very same list when there is nothing to exclude | test group `strict_exclusion_identity` (3 tests) |
| D61 | Compression still wraps the session middleware with the original options | test group `strict_middleware_order` (3 tests) |
| D62 | No route was added or renamed anywhere under the api prefix | test group `strict_route_surface` (2 tests) |
| D63 | Every documented module-level name is still importable from the web layer | test group `strict_module_surface` (2 tests) |
| D64 | The login gate answers before the body, the path or the query are read | test group `strict_gate_ordering` (4 tests) |
| D65 | The integer query helper still falls back to the default instead of raising | test group `strict_int_parsing` (2 tests) |
| D66 | Client address resolution keeps its header precedence | test group `strict_client_address` (2 tests) |
| D67 | Compression still kicks in only above the original threshold | test group `strict_compression_threshold` (3 tests) |
| D68 | The session cookie keeps its name, its flags and its thirty-one day life | test group `strict_cookie_flags` (3 tests) |
| D69 | The idle-instance reaper keeps the hour boundary exactly where it was | test group `strict_reaper_boundary` (3 tests) |
| D70 | Registry entries keep their three keys and their datetime stamp | test group `strict_registry_shape` (3 tests) |
| D71 | Not one token of the old stack survives anywhere in the python sources | test group `strict_old_stack_sweep` (2 tests) |
| D72 | The manifest declares the new stack once, keeps every crawler pin and stays duplicate free | test group `strict_manifest_hygiene` (4 tests) |
| D73 | A patched history lookup is visible to the running endpoint | test group `strict_history_late_binding` (1 test) |
| D74 | A patched statistics counter is visible to the running endpoint | test group `strict_statistics_late_binding` (1 test) |
| D75 | A patched metadata lookup is visible when a crawl is read | test group `strict_crawl_read_late_binding` (1 test) |
| D76 | A patched loader is visible when a crawl is loaded into the session | test group `strict_crawl_load_late_binding` (1 test) |
| D77 | A patched delete backend is visible to the delete endpoint | test group `strict_crawl_delete_late_binding` (1 test) |
| D78 | A patched archive backend is visible to the archive endpoint | test group `strict_crawl_archive_late_binding` (1 test) |
| D79 | A truncated JSON body is answered with the application envelope | test group `strict_truncated_body_envelope` (1 test) |
| D80 | An absent request body is answered with the application envelope | test group `strict_absent_body_envelope` (1 test) |
| D81 | A plain-text body is answered with the application envelope | test group `strict_text_body_envelope` (1 test) |
| D82 | The refusal envelope never leaks the framework detail key | test group `strict_envelope_has_no_detail` (1 test) |
| D83 | A failing settings manager is reported through the envelope | test group `strict_settings_failure_envelope` (1 test) |
| D84 | A failing crawler call is reported through the envelope | test group `strict_crawler_failure_envelope` (1 test) |
| D85 | The response helper encodes a datetime the way the encoder does | test group `strict_encoder_datetime` (1 test) |
| D86 | The response helper encodes sets and decimals through the encoder | test group `strict_encoder_containers` (2 tests) |
| D87 | Every endpoint the application publishes is awaitable | test group `strict_async_surface` (2 tests) |
| D88 | The inline export prefers a supplied local payload | test group `strict_export_local_payload` (1 test) |
| D89 | Companion export files fall back to CSV for an unknown format | test group `strict_export_companion_fallbacks` (2 tests) |
| D90 | The exclusion patterns reach every issue surface | test group `strict_exclusion_reach` (3 tests) |
| D91 | Every remaining expectation about the login gate and the request helpers | test group `hard_authorization_gate` (18 tests) |
| D92 | Every remaining expectation about the wire envelope and the session cookie | test group `hard_json_envelope` (24 tests) |
| D93 | Every remaining failure-reporting and late-binding corner case | test group `hard_failure_envelopes` (33 tests) |
| D94 | Every remaining corner case of the issue-exclusion helpers | test group `hard_issue_exclusion` (10 tests) |
| D95 | Every remaining corner case of the inline export endpoint | test group `hard_export_data_api` (18 tests) |
| D96 | Every remaining corner case of the streaming export endpoint | test group `hard_export_stream_api` (28 tests) |
| D97 | Every remaining byte-level expectation of the in-memory export formatters | test group `hard_export_formatters` (10 tests) |
| D98 | Every remaining expectation about the per-session crawler registry | test group `hard_session_instances` (19 tests) |
| D99 | Every remaining expectation of the migration contract itself | test group `hard_migration_contract` (19 tests) |
| D100 | Every remaining byte-level expectation of the streaming export helpers | test group `hard_export_streams` (14 tests) |
| D101 | Every remaining expectation about the application wiring and the route table | test group `hard_app_wiring` (20 tests) |
