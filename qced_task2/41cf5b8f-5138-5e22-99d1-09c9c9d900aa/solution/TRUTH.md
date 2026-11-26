# TRUTH: sushy-tools Redfish emulator, Flask → FastAPI

Private to graders. Never shown to the agent.

## Provenance

- Upstream: `https://github.com/openstack/sushy-tools` (GitHub mirror of `opendev.org/openstack/sushy-tools`), Apache-2.0.
- Base commit: `81ac261cf1a5e525af048d1a757f83a1afc2ab6b` ("Add empty FirmwareInventory collection stub under UpdateService", 2026-07-29). The upstream default branch is still on Flask; no public FastAPI port exists.
- Reference: a privately written migration (not published anywhere), recorded as local commit `f02cb4e565e88886c9d2fd2f04f75390cb44a0a4` on top of the base. `fix.patch` is `git diff base..reference`: 12 files, +554/−329.

## What the reference does

- `requirements.txt`: drops `Flask>=1.0.2` and `WebOb>=1.7.1`; adds `fastapi>=0.100.0`, `uvicorn>=0.20.0`, `Jinja2>=3.0.0`. `test-requirements.txt` adds `httpx>=0.23.0`.
- `main.py`: `Application(fastapi.FastAPI)` built with `openapi_url=None, docs_url=None, redoc_url=None, redirect_slashes=False`; `router.route_class = api_utils.RedfishRoute`; `config` is a dict filled by `_load_config_file` (exec of the config file, upper-case keys); a Jinja2 `Environment` over `emulator/templates` replaces `flask.render_template`; one handler for `starlette.HTTPException` and `Exception` (`all_exception_handler`) renders `error.json`, turns `AliasAccessError` into a 307 with Werkzeug's redirect page and `Location`, and maps Starlette 404/405 to the old Werkzeug descriptions via a local `HTTPError`. Every `@app.route` becomes `@app.api_route(..., methods=[...])`; `<identity>` → `{identity}`; `flask.request` → an injected `fastapi.Request`; `flask.request.json` → `api_utils.JsonBody` via `Depends(api_utils.json_body)`; `flask.jsonify` → `JSONResponse`. `main()` calls `uvicorn.run(app, host, port, **ssl_options)` with `ssl_version=PROTOCOL_TLSv1_2` when a certificate and key are given.
- `api_utils.py`: logging through `logging.getLogger('sushy_tools.emulator.main')`; `instance_denied(config, **kwargs)`; `ensure_instance_access` is a FastAPI dependency reading `request.path_params`; `returns_json` builds a Starlette `Response` with `media_type='application/json'`; `RequestBodyError`/`InvalidJSONBody` (400)/`UnsupportedMediaType` (415) reproduce Werkzeug's messages; `RedfishRoute` matches both trailing-slash forms (a missing slash only when the method also matches) and routes every exception through the app's `Exception` handler.
- `auth_basic.py`: `BasicAuthMiddleware` is ASGI 3. It builds a CGI-style mapping from `scope['headers']` for the unchanged `parse_header`/`parse_token`/`authenticate`, then forwards a copy of the scope with `authorization` dropped and `x-user`/`x-user-name` appended; failures are sent as `JSONResponse(error_body(e), status_code=e.code, headers=dict(e.headers))`, which gives the header order `www-authenticate, content-length, content-type`. `RedfishAuthMiddleware` overrides `error_body`.
- Controllers (`certificate_service`, `update_service`, `virtual_media`): Flask blueprints → `fastapi.APIRouter(route_class=api_utils.RedfishRoute)`, `ensure_instance_access` as a dependency, JSON bodies through `JsonBody`.
- Tests: `test_main.py` uses `fastapi.testclient.TestClient` directly, and the tests read `response.json()` and `response.content`; `EmulatorTestCase` uses `follow_redirects=False`; the `main()` test patches `main.uvicorn.run`. `test_api_utils.py` passes `main.app.config` to `instance_denied`. `test_auth_basic.py` drives the middleware with ASGI scopes and `AsyncMock`s. A reno note announces the switch.

## How verification works

- Hidden tests: the reference commit's whole `sushy_tools/tests` tree (463 tests, unchanged), plus `sushy_tools/tests/unit/emulator/test_migration_contract.py` (6 contract tests): `Application` subclasses `fastapi.FastAPI`, `requirements.txt` lists fastapi/uvicorn/jinja2 and no flask/webob/werkzeug, `test-requirements.txt` lists httpx, no non-test module imports flask/werkzeug/webob (AST scan), `BasicAuthMiddleware.__call__` is a coroutine function, and `GET /redfish/v1/` is served over ASGI with `application/json`.
- The verifier deletes the submission's `sushy_tools/tests`, writes the hidden tree, installs `requirements.txt` and `test-requirements.txt` offline from the wheelhouse (plus `pytest` and `httpx` if missing), and runs pytest once. 469 tests in 14 groups.
- `libvirt-python` (from `test-requirements.txt`) is built in the image against Debian bookworm's `libvirt-dev`; `libvirt0` is installed at runtime so the 99 libvirt driver tests run.
- Absent rule: `requirements.txt` still lists Flask, or `sushy_tools/emulator/main.py` still imports flask → reward 0, judge skipped.
- Expected: oracle 1.0 (469/469 on the reference in `python:3.12-slim-bookworm`; the 469th test only reads the `httpx` line the reference adds to `test-requirements.txt`), nop 0.0.
- The resource drivers and `memoize` are pass-to-pass: they pass on any submission that keeps those modules and installs. They form the single group `unchanged_drivers` (1/14 of `test_outputs`) so that dropping Flask from the manifests without migrating cannot collect a large share of the score.

## Pitfalls an agent is likely to hit

- Keeping `strict_slashes=False` semantics: FastAPI's `redirect_slashes` answers 307 instead of serving both forms; a missing slash with the wrong method must be 404, not 405.
- 404/405/500 bodies must come from `error.json` with a non-empty message, not FastAPI's `{"detail": ...}`. The reference keeps Werkzeug's descriptions; the tests do not require that wording.
- `AliasAccessError` must redirect with 307 to the same route for the resolved identity, with a `Location` header.
- A fresh `Application()` must have no routes (the authenticated tests expect 404 with valid credentials and 401 without).
- `config` must be a dict read per request (tests patch it with `mock.patch.dict` and expect the next request to see it); caching settings at import time breaks the feature-set and allowed-instance tests.
- The ASGI auth middleware's forwarded scope must contain only the original keys; adding `user` or other keys fails the exact-equality assertion. The 401 header order is checked exactly.
- `main()` must call `uvicorn.run` exactly once through the module attribute `main.uvicorn`; `from uvicorn import run` breaks the patch.
- JSON routes must still return 400 for malformed JSON and 415 for a non-JSON body; FastAPI's own body parsing gives 422.
- Async route handlers that call the blocking libvirt/nova drivers would block the loop; the reference keeps handlers synchronous.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | HTTP basic authentication works through the ASGI middleware, and an authenticated app without routes answers 404 | test group `authentication` |
| D2 | Allowed-instance restrictions are decided from the settings mapping | test group `instance_access` |
| D3 | Service root, error handling, registries and task service keep their responses | test group `common_routes` |
| D4 | Chassis collection, resource, thermal and indicator PATCH routes | test group `chassis_routes` |
| D5 | Manager collection, resource and PATCH routes, including invalid JSON | test group `manager_routes` |
| D6 | System collection, resource, reset, boot and power routes | test group `system_routes` |
| D7 | BIOS settings and secure-boot routes | test group `bios_and_secure_boot` |
| D8 | Storage, drives, volumes and ethernet interface routes | test group `storage_and_nics` |
| D9 | Resources are advertised and served according to the configured feature set | test group `feature_set_advertising` |
| D10 | main() installs the SIGCHLD handler and serves with uvicorn; zombie cleanup and its logging | test group `server_lifecycle` |
| D11 | Certificate service routes keep their responses and errors | test group `certificate_service` |
| D12 | Virtual media routes: insert, eject, patch and their errors | test group `virtual_media_routes` |
| D13 | The libvirt, nova, ironic and fake systems drivers, the static resource drivers, the virtual-media drivers (with IP family validation) and memoize keep their behaviour | test group `unchanged_drivers` |
| D14 | The emulator is a FastAPI application served over ASGI, with Flask, Werkzeug and WebOb gone and httpx declared in `test-requirements.txt` | test group `migration_contract` |

## Corrections

tests/config.json grades 494 test ids in 14 groups. Beyond the 463 + 6 counted above, it adds 25 tests in `test_wire_contract.py`, `test_request_contract.py` and `test_method_contract.py`, so the oracle result is 494/494.

The gold's own tests differ from the hidden tree in how they read responses. They use the native API everywhere, including in `controllers/test_virtual_media.py`, `controllers/test_certificate_service.py` and `resources/test_update_service.py`, which the instruction says to keep unchanged. The hidden tree in `tests/config.json` keeps a `FlaskStyleResponse` adapter so those modules run unchanged, and an agent that follows the instruction needs a similar one. The hidden tree replaces the submission's tests at grading, so this choice does not affect the test score. The gold's repository suite has 480 tests, 3 of them added to `test_wire_contract.py` for the two facts below and for routes declaring nothing FastAPI would validate.

Two behaviours look like defects but are the Flask release's, measured on both stacks with the fake driver. A denied instance answers 500 with the message `'function' object has no attribute 'NotFound'`, because `error` in `api_utils` is the logging helper in both. A 405 has no `Allow` header, because the error handler builds a new response in both.

## Hardening: recorded wire contract

`tests/config.json` also carries `test_recorded_wire.py` and its table `recorded_wire.json`: 1,757 requests in 11 of the 14 groups, one parametrized test per group, so the 494 test ids become 505 (2,251 test cases, all passing on the reference) and the groups stay 14. Every expectation was measured on the Flask release at the base commit, on the fake and static drivers; the 7 requests the reference does not reproduce (`OPTIONS /redfish/v1`, where Flask sends no `Allow`) are not in the table. The families: every method on both slash forms of every URL, content types and raw bodies on each route that reads JSON, a handler's earlier checks against a bad body, repeated slashes and other URL forms, identities needing decoding or escaping, feature sets, allowed instances, credentials against each kind of URL, and `jsonify`'s byte format. A framework-generated message is only required to be non-empty; the emulator's own messages are compared. Two accidents of the release stay out on purpose: a denied instance's 500 and a `HEAD` that falls through the handler's method branches on the volumes collection.

Because of them, `required_manifests` names `pyproject.toml`, the image sets `PBR_VERSION` and `solve.sh` installs the migrated requirements. Those are for the reviewers' default build and test commands; the grader installs for itself in a scratch tree.
