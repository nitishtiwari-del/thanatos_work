# TRUTH — AKTools: FastAPI/uvicorn → Flask/WSGI

Private notes for graders. Not visible to the agent.

## What the reference solution does

AKTools wraps the AKShare data library in an HTTP API. The reference commit replaces the FastAPI/ASGI
web layer with Flask/WSGI across eight files and adds a behaviour suite. Nothing about the data flow,
the authentication model or the templates changes — only the framework bindings.

| file | change |
|---|---|
| `aktools/main.py` | `FastAPI(...)` → `Flask(import_name=__name__, template_folder=get_template_path())`; `app.json.ensure_ascii = False`; `FileResponse` → `send_file`; `Jinja2Templates.TemplateResponse` → `render_template` with keyword context; `CORSMiddleware` → `flask_cors.CORS`; `app.include_router(..., prefix=...)` → `app.register_blueprint(..., url_prefix=...)`; `uvicorn.run` → `app.run`; handlers lose `async` |
| `aktools/core/api.py` | `APIRouter()` → `Blueprint(name="api", import_name=__name__)`; `JSONResponse(status_code=..., content=...)` → `jsonify(...)` plus `resp.status_code`; `request.query_params` → `request.query_string.decode("utf-8")`; `HTMLResponse` → `Response(..., mimetype="text/html")`; the two `root` handlers are split into `root_private` / `root_public` (Flask needs unique endpoint names); `Depends(get_current_active_user)` → an explicit call at the top of the handler |
| `aktools/login/user_login.py` | `APIRouter()` → `Blueprint(name="auth", import_name=__name__)`; `OAuth2PasswordBearer` / `OAuth2PasswordRequestForm` dropped; `get_current_user` / `get_current_active_user` become synchronous and return `(user, error_response)` tuples, parsing `Authorization: Bearer <token>` by hand; `HTTPException` → `jsonify` + `status_code`; `/token` reads `request.form` |
| `aktools/cli.py` | `python -m uvicorn main:app --host ... --port ... --app-dir ...` → `python -m flask --app main run --host ... --port ...`, run with `cwd=app_dir`; the `/docs` hint is removed |
| `requirements.txt` | `fastapi`, `uvicorn`, `python-multipart` → `flask>=3.0.0`, `flask-cors>=4.0.0`, `gunicorn>=21.2.0`; trailing newline added |
| `setup.py` | same swap inside `install_requires` (no `gunicorn` there) |
| `Dockerfile` | installs `flask flask-cors gunicorn` instead of `fastapi uvicorn gunicorn`; `CMD` drops `-k uvicorn.workers.UvicornWorker` |
| `tests/test_behaviour.py` | new: 8 Flask-test-client checks of the migrated HTTP surface |

Key behavioural detail: `app.json.ensure_ascii = False` is what keeps the Chinese error strings byte-identical
to FastAPI's `JSONResponse` output. Without it Flask emits `\uXXXX` escapes and `json_encoding` fails.

## Where the difficulty comes from

The grading surface is deliberately strict: 83 hidden tests in 26 all-or-nothing groups. A group scores
only when every test in it passes, so an almost-right edge case forfeits the whole group. The checks that
separate a careful migration from a plausible one come from the hand-written `Authorization` parse in
`get_current_user`, which is `(authorization or "").partition(" ")` followed by `scheme.lower() != "bearer"`:

| header | reference answer | why a naive port gets it wrong |
|---|---|---|
| `bearer akshare`, `BEARER akshare`, `BeArEr akshare` | **authenticated** (falls through to the 404 interface lookup) | `startswith("Bearer ")` rejects them |
| `Bearer` (bare), `Bearer ` (trailing space), `Bearer  akshare` (two spaces) | `401 Invalid authentication credentials` | the scheme *is* present, so "no token" is a credentials failure, not a missing-header failure; `.split()` or a truthiness check on the token reports `Not authenticated` |
| `Bearer\takshare`, `Bearerakshare` | `401 Not authenticated` | `partition(" ")` means a non-space separator is not a bearer header at all; `.split()` would accept the tab |
| absent, empty, `Basic …`, `Token …`, `akshare` | `401 Not authenticated` | — |

Other edge cases a sloppy port fails:

- **Ordering.** `root_private` calls `get_current_active_user()` *before* `dir(ak)`, so an anonymous request
  to a real interface name is `401`, never `404` (`auth_ordering`).
- **Form-only credentials.** `/token` reads `request.form`, so credentials sent as a JSON document get the
  same `400` as no credentials at all (`token_rejection`).
- **Credentialed CORS.** `supports_credentials=True` makes flask-cors echo the origin and add
  `Access-Control-Allow-Credentials: true` and `Vary: Origin`, on error responses too — and emit *nothing*
  when the request carries no `Origin`. A hardcoded `Access-Control-Allow-Origin: *` fails both halves
  (`cors_contract`).
- **Disabled user.** `400 Inactive user` carries no `WWW-Authenticate`, unlike the two `401`s
  (`auth_challenge_header`, `inactive_user`).
- **Bare content type.** `jsonify` sets `application/json` with no charset parameter (`json_encoding`).
- **Strict slashes and no extra routes.** `/version/`, `/api/`, `/auth` are all `404`, and the served surface
  must be exactly the eight original rules (`routing_semantics`, `route_surface`).

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | `/version` keeps its four keys, reports the installed versions, refuses write methods and answers HEAD empty | test group `version_endpoint` |
| D2 | `/` renders `homepage.html` with the request host and both library versions | test group `homepage_rendering` |
| D3 | `/favicon.ico` still serves the packaged icon as an image | test group `favicon_asset` |
| D4 | `POST /auth/token` issues `{access_token, token_type}` from form data, and that token authenticates | test group `token_issuance` |
| D5 | `POST /auth/token` returns one indistinguishable 400 for every bad, partial, missing or JSON-encoded credential | test group `token_rejection` |
| D6 | `/auth/token` accepts only POST and advertises POST, not GET | test group `token_method_discipline` |
| D7 | The bearer scheme is case-insensitive, and a missing, foreign or badly separated scheme is `Not authenticated` | test group `auth_scheme_parsing` |
| D8 | A bearer header whose token resolves to no user is `Invalid authentication credentials` | test group `auth_credential_failures` |
| D9 | Every 401 carries `WWW-Authenticate: Bearer`; an accepted request does not | test group `auth_challenge_header` |
| D10 | The private route authenticates before the interface lookup; the public route needs no credentials | test group `auth_ordering` |
| D11 | A disabled user is refused `400 {"detail": "Inactive user"}` without the challenge header | test group `inactive_user` |
| D12 | The auth helpers keep their `(user, error_response)` contract, lookup results, models and password scheme | test group `auth_helpers` |
| D13 | `/api/public/<item_id>` reports an unknown interface with the original 404, before reading query params | test group `public_interface_lookup` |
| D14 | `/api/private/<item_id>` repeats that lookup after authentication | test group `private_interface_lookup` |
| D15 | JSON stays UTF-8 on every JSON route and declares a bare `application/json` | test group `json_encoding` |
| D16 | `/api/show` and `/api/show-temp/<interface>` still serve the PyScript pages with name and host | test group `pyscript_pages` |
| D17 | Undefined paths 404, read-only routes refuse POST, no trailing-slash or bare-prefix variants | test group `routing_semantics` |
| D18 | CORS echoes the origin, allows credentials, varies on Origin, covers errors, answers preflight, and is silent with no Origin | test group `cors_contract` |
| D19 | The CLI keeps its version flags, host/port/auto options and defaults, and never names the ASGI server | test group `cli_contract` |
| D20 | `main:app` is a Flask WSGI application with the `api` and `auth` blueprints under their prefixes | test group `app_object` |
| D21 | The route surface is exactly the original one, nothing added or renamed, methods preserved | test group `route_surface` |
| D22 | `requirements.txt` and `setup.py` declare the new framework, not the old one, and no module imports it | test group `dependency_manifests` |
| D23 | The manifests declare the WSGI server, and the container serves `main:app` with gunicorn | test group `wsgi_server` |
| D24 | No ASGI-to-WSGI bridge is imported or declared | test group `no_asgi_shim` |
| D25 | The auto-generated documentation endpoints are gone | test group `docs_routes_removed` |
| D26 | The auth helpers and the data API blueprint keep their public names | test group `public_names` |
| D27 | Responses stay identical in status, shape, headers and encoding | judge criterion `TS-01` |
| D28 | Request handling is synchronous; no ASGI-only plumbing remains | judge criterion `TS-02` |
| D29 | The change stays scoped to the framework swap | judge criterion `TS-03` |
| D30 | Routing, request reading and responses use the new framework's own primitives | judge criterion `TS-04` |
| D31 | Authentication failures return explicit HTTP responses, not swallowed exceptions | judge criterion `TS-05` |
| D32 | The repository's own test files are left intact and unweakened | judge criterion `TS-06` |
| D33 | JSON payloads go through the framework's serialization helper consistently | judge criterion `TS-07` |

## Grading notes and known leftovers

The reference commit is not a perfectly clean sweep. These are deliberate scope limits, and the hidden
suite is written so none of them can cause a false failure:

- `aktools/config.py` still has `log = logging.getLogger("uvicorn")`. It is a logger *name*, not an
  import, so the import scan in `test_application_modules_do_not_import_the_previous_framework` matches
  only `from|import` lines and ignores it. Do not tighten that check to a bare substring search.
- `requirements-dev.txt` still lists `fastapi`, `uvicorn` and `python-multipart`. Only `requirements.txt`
  and `setup.py` are treated as runtime manifests, by both `absent_when` and the contract tests.
- `README.md`, `docs/` and `mkdocs.yml` still describe FastAPI. Prose is out of scope, and no judge
  criterion asks for documentation updates — one that did would fail the reference.
- `aktools/schema/version.py` keeps `VersionBase`, now unused (`/version` returns a plain dict).
- `aktools/core/api.py` keeps two commented-out `# print(decode_params)` lines inherited from the base
  commit. No criterion penalises leftover commented code, for the same reason.

Hidden-suite environment decisions:

- `tests/test_demo.py::test_demo` from the reference commit is **excluded**. It calls
  `ak.stock_zh_a_hist()` against a live endpoint, so it cannot run in the offline verifier — and it
  fails even with network. Keeping it would make oracle < 1.0.
- `tests/conftest.py` is verifier-owned and stubs the PyPI release lookup used by `/` and `/version`
  (`aktools/utils.py::get_latest_version`, which catches only `ProxyError` and so raises offline). The
  stub is installed at the `requests` layer (`requests.get` and `requests.Session.request`) so it holds
  regardless of how the route reaches the helper. Without it those two routes answer 500 offline.
- No test asserts the favicon's exact MIME type. `send_file` derives it from the system mapping, which
  gives `image/x-icon` on some hosts and `image/vnd.microsoft.icon` on others, so the check stays at
  `image/*`.
- No test touches a real AKShare interface. Every data-route test uses `not_a_real_interface`, which
  `dir(ak)` rejects before any `eval`, so the suite needs no network. `stock_zh_a_hist` appears only in
  requests that are rejected by authentication first, or in template rendering.
- `target_dependency` carries no `version`: the reference pins `flask>=3.0.0`, and QC-O2's manifest grep
  for `flask` also matches `flask-cors>=4.0.0`, so an exact version would fail on a correct solution.
- `qc.test_cmd` is empty on purpose, so QC-O3 grades the oracle through the verifier image instead of
  re-running the repository's own network-dependent suite inside the probe container.

Scoring: `reward = 0.8 × (passed groups / 26) + 0.2 × judge`. An unmigrated workspace trips `absent_when`
(fastapi/uvicorn still declared in `requirements.txt`, or still imported by `aktools/main.py`,
`aktools/core/api.py` or `aktools/login/user_login.py`) and scores exactly 0 with the judge skipped.
