# LibreCrawl — repository notes

## Layout

- `main.py` — the whole web layer: a flat module holding the FastAPI app, every
  route, the export formatters and the per-session crawler registry.
- `src/` — the crawler engine (threads, SQLite persistence, event journal).
  Framework agnostic; the web layer only calls into it.
- `web/` — Jinja templates (`web/templates`) and assets (`web/static`, mounted
  at `/static` under the name `static`).
- `tests/` — plain scripts, no test framework, no extra dependencies:
  `fixture_tests.py` (crawler against local fixture sites), `web_tests.py`
  (the app under Uvicorn, driven with `requests`), `crawl_harness.py`
  (end-to-end against a running instance).

## Web layer conventions

- Stack: FastAPI + Uvicorn, `SessionMiddleware` for signed-cookie sessions and
  `GZipMiddleware` for compression. Startup and shutdown run through `lifespan`.
- Handlers are **sync** `def` so Uvicorn runs them in its threadpool: the
  crawler, the exports and SQLite all block, and must never block the loop.
- A JSON body is read with `data: dict = Depends(json_body)`, never as a
  declared body parameter, so the `require_login` dependency (solved first)
  answers before any payload or path parameter is parsed.
- Auth lives in one dependency (`require_login`) plus one exception handler for
  `AuthRequired`: 401 JSON for `/api/...`, a 302 to `/login` for pages.
- Responses go through `json_response(...)` (compact JSON) and query integers
  through `_arg_int(request, name, default)`, which stays lenient the way
  Flask's `request.args.get(..., type=int)` was.
- Per-request context is explicit: `get_or_create_crawler(request)`,
  `get_session_settings(request)`, `get_client_ip(request)` and friends read
  `request.session`.
- `/api/crawls/list` and `/api/crawls/stats` must stay declared before
  `/api/crawls/{crawl_id}`, or the literal paths never match.
- The feature flags (`LOCAL_MODE`, `DISABLE_REGISTER`, `DISABLE_GUEST`,
  `DEMO_MODE`, `SKIP_AUTH`) are module globals read at request time, so tests
  can flip them without re-importing.
- `main` neutralises `nest_asyncio.apply()`: the crawler calls it, but its
  process-global `asyncio.Task` patch breaks the ASGI server's event loop.
  The crawler's `asyncio.run(...)` calls happen on worker threads, which have
  no loop of their own, so nothing needs the patch.
- Command line parsing uses `parse_known_args()` so importing `main` under an
  ASGI server or a test runner cannot die on foreign argv.

## Environment

Dependencies come from `requirements.txt` only. The sandbox is offline: install
from the local wheelhouse (`/opt/wheelhouse`, `PIP_NO_INDEX=1`). Playwright
browsers are not installed there, so the one JavaScript-rendering test in
`fixture_tests.py` cannot pass offline.
