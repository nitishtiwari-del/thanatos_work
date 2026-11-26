# sushy-tools

Two emulators live here:

* `sushy_tools/emulator` - the dynamic Redfish emulator (`sushy-emulator`),
  a **FastAPI** application served by **uvicorn**.
* `sushy_tools/static` - the static Redfish emulator (`sushy-static`), a
  plain `http.server` application.

## Emulator layout

* `main.py` holds `Application` (a `fastapi.FastAPI` subclass), the module
  level `app` instance with all the Redfish routes, the
  `RedfishAuthMiddleware` and the `sushy-emulator` entry point `main()`.
  * `Application.config` is a plain `dict`, read while a request is served,
    filled from the Python configuration file named by `--config` or
    `SUSHY_EMULATOR_CONFIG` (only upper-case names) and by `extra_config`.
  * `Application.render_template` renders the Jinja2 templates in
    `emulator/templates`, which are JSON documents and are rendered without
    escaping (values are serialized with the `tojson` filter).
  * `Application.error_response` turns exceptions into Redfish error
    documents; it also serves the alias redirects (`AliasAccessError` ->
    307) and is registered as the handler of `HTTPException` (404, 405) and
    of unexpected exceptions.
  * Resource drivers are exposed as memoized properties (`systems`,
    `managers`, `chassis`, `indicators`, `vmedia`, `storage`, `drives`,
    `volumes`) and never depend on the web framework.
* `api_utils.py` holds the web helpers: `route` (registers a handler with
  and without a trailing slash, and for HEAD on readable resources),
  `RedfishRoute` (error rendering), `JsonResponse` (pre-rendered JSON
  document), `JsonBody` (the JSON request body, 415 when the body is not
  declared as JSON and 400 when it is malformed) and `INSTANCE_ACCESS`
  (restricts a resource to `SUSHY_EMULATOR_ALLOWED_INSTANCES`).
* `auth_basic.py` holds the ASGI `BasicAuthMiddleware`; it replaces the
  credentials with the `X-User` and `X-User-Name` headers.
* `controllers/` holds the certificate service, virtual media and update
  service as `fastapi.APIRouter` instances; they reach the application
  through `request.app`.

## Conventions

* Handlers are plain (synchronous) functions, so the blocking drivers run in
  a worker thread; only dependencies such as `api_utils.json_body` are
  asynchronous.
* A handler returns either a rendered template (served as
  `application/json`) or an `api_utils.JsonResponse` when it needs a status
  code or headers of its own.
* Register one handler per HTTP method and declare path parameters in the
  handler signature.

## Testing

* `python -m pytest sushy_tools/tests` or `stestr run` (the gate uses
  `tox -e py3`), `tox -e pep8` runs pre-commit (hacking, flake8 with
  `flake8-import-order`, codespell); lines are at most 79 characters.
* `sushy_tools/tests/unit/emulator/test_main.py` provides
  `EmulatorTestCase` (a `fastapi.testclient.TestClient` over the module
  level `app`) and `patch_resource` to mock the drivers; responses are
  `httpx` responses, so use `response.json()` and `response.content`.
* Dependencies are installed from the wheel cache in `/opt/wheelhouse`
  (there is no network access).
