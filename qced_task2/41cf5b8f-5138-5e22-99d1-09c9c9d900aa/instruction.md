# Move the sushy-tools Redfish emulator from Flask to FastAPI

The sushy-tools repository is checked out at `/workspace`. Its dynamic Redfish emulator (`sushy_tools/emulator`) runs on Flask and Werkzeug, and its HTTP basic authentication is a WebOb-based WSGI middleware. Migrate the emulator to FastAPI served by uvicorn. A Redfish client must not be able to tell the migrated emulator from the current release: every observable behaviour stays exactly as it is at this commit.

## Environment

There is no network access. `pip` installs only from the offline wheel cache at `/opt/wheelhouse` (`PIP_NO_INDEX=1`, `PIP_FIND_LINKS=/opt/wheelhouse`), which holds the current dependencies plus `fastapi`, `uvicorn`, `jinja2` and `httpx`. Do not try to download packages or fetch code.

## Dependencies

- In `requirements.txt`, remove `Flask` and `WebOb` and add `fastapi>=0.100.0`, `uvicorn>=0.20.0` and `Jinja2>=3.0.0`, keeping the repository's lower-bound style and every other line.
- In `test-requirements.txt`, add `httpx>=0.23.0`, which the FastAPI test client needs.
- No module under `sushy_tools/` outside the tests may import `flask`, `werkzeug` or `webob` after the migration.

## Interfaces that must keep working

The repository's tests drive the emulator through these names, so keep them exactly as described.

In `sushy_tools.emulator.main`:

- `Application` must be a subclass of `fastapi.FastAPI` whose constructor takes no arguments, and the module-level `app` must be an `Application` instance that works with `fastapi.testclient.TestClient`.
- Register the Redfish routes and the certificate-service, virtual-media and update-service controllers on the module-level `app`; a freshly constructed `Application()` must keep having no Redfish routes.
- `Application.config` must be a plain mutable `dict` of settings that requests read when they run, so a key added, changed or popped between requests takes effect on the next request.
- The `Application` method `configure(config_file=None, extra_config=None)` must keep loading the Python configuration file named by `config_file` (only its upper-case names, as Flask's `from_pyfile` did), then merge `extra_config`, and install the basic-auth middleware once when `SUSHY_EMULATOR_AUTH_FILE` is set; the constructor must keep calling `configure(config_file=os.environ.get('SUSHY_EMULATOR_CONFIG'))`.
- Keep `Application.logger` as the `logging.Logger` the emulator logs through, keep `systems`, `managers`, `chassis`, `indicators`, `vmedia`, `storage`, `drives` and `volumes` as properties on the `Application` class, and keep `render_template(name, **params)` rendering the Jinja2 templates in `sushy_tools/emulator/templates`.
- `main()`, the `sushy-emulator` console script, must keep every command-line flag and the `SIGCHLD` handler, and must serve `app` with a single call to `uvicorn.run(...)`, with `uvicorn` imported as a module in `sushy_tools.emulator.main`; `--ssl-certificate` and `--ssl-key` must keep serving TLS 1.2.
- Keep `parse_args` and `cleanup_zombies` with their names and behaviour.

In `sushy_tools.emulator.api_utils`:

- `instance_denied(config, **kwargs)` must take the settings mapping as its first positional argument, for example `instance_denied(app.config, identity='x')`, and keep its result: nothing is denied when `SUSHY_EMULATOR_ALLOWED_INSTANCES` is absent, otherwise an identity is denied unless it is listed.

In `sushy_tools.emulator.auth_basic`, `BasicAuthMiddleware(app, auth_file)` becomes an ASGI middleware called as `await middleware(scope, receive, send)`:

- It must pass a scope whose `type` is not `http` to the wrapped app unchanged, and must read nothing from an `http` scope except `type` and `headers`.
- On successful authentication it must await the wrapped app exactly once, with the same `receive` and `send` and a copy of `scope` that differs only in `headers`: the `authorization` header removed and `(b'x-user', <user name>)` then `(b'x-user-name', <user name>)` appended. It must send nothing itself.
- When authentication fails it must not call the wrapped app, and must send exactly two messages: an `http.response.start` message with no keys besides `type`, `status` and `headers`, carrying status 401 and exactly the headers `www-authenticate: Basic realm="Baremetal API"`, `content-length` and `content-type: application/json`, in that order, then one `http.response.body` message whose `body` is the JSON error the current middleware produces, such as `{"error": {"message": "Authorization required", "code": 401}}` for a request without credentials.
- Keep the module-level helpers `validate_auth_file`, `authenticate`, `auth_entry`, `parse_token`, `parse_header` and `unauthorized` in `auth_basic` with their current names, signatures, return values and errors; `parse_header` keeps reading the `HTTP_AUTHORIZATION` key of a CGI-style mapping, and `authenticate` keeps returning the `HTTP_X_USER` and `HTTP_X_USER_NAME` entries.
- `RedfishAuthMiddleware` in `main` must keep taking `(app, auth_file)`, keep leaving `/`, `/redfish` and `/redfish/v1` unauthenticated and keep its Redfish error document.

## Behaviour contract

- Every Redfish URL must keep its methods, status codes, `Content-Type` and `Location` headers, JSON bodies, error documents, alias redirects, instance restrictions, feature sets (`full`, `vmedia`, `minimum`), persisted state and virtual-media actions exactly as the Flask release produces them.
- Every JSON response must keep the `Content-Type: application/json` media type.
- Routes must answer both with and without a trailing slash, as Flask did with `strict_slashes` turned off.
- Unknown URLs must give 404, unsupported methods 405 and unexpected exceptions 500, each rendered with the emulator's `error.json` template, and the emulator's own errors must keep their status codes and messages.
- A request body that is not valid JSON must give 400 and a body that is not declared as JSON must give 415 on routes that read JSON, as Flask's `request.json` did.
- The wording Werkzeug generates for those router and request errors is not part of the contract: keep their status, media type and `error.json` structure, with a non-empty `message`.
- Keep what Flask adds to every rule without any view code: `OPTIONS` must answer on every URL with the rule's methods in `Allow` and an empty body, and `HEAD` must answer with an empty body wherever `GET` is served.
- Keep Werkzeug's URL handling: a URL with repeated slashes must get a 308 to the merged URL with its query string kept when the method is served there and 405 when it is not, and a URL missing the trailing slash its rule ends in must be served only for that rule's methods, any other method getting 404.
- A response rendered from `error.json` must carry only that document's headers, so a 405 has no `Allow` header.
- A route must read its body only where the Flask handler read `flask.request.json`: the checks that come first (feature set, instance lookup, alias redirect) must still answer when the body is missing, undeclared or invalid.
- Documents the Flask release serialized with `flask.jsonify`, such as the manager resource, must keep that wire format: sorted keys, no whitespace between tokens and one trailing newline.
- These rules must hold in every route area named under Scoring and behind the basic-auth middleware.
- Keep the libvirt, nova, ironic and fake systems drivers, the static resource drivers, the virtual-media drivers and `sushy_tools.emulator.memoize` working as they do now; they do not depend on the web framework.

## Repository tests

- Port the tests that use the Flask test client or the WSGI middleware (`sushy_tools/tests/unit/emulator/test_main.py`, `test_api_utils.py` and `test_auth_basic.py`) to the FastAPI test client and the ASGI middleware without dropping, skipping or weakening any test, and keep every other test unchanged.

The whole suite must pass with `python -m pytest sushy_tools/tests` from `/workspace`.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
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

Your work is graded by 14 equally weighted groups of behaviour tests. A group passes only if every test in it passes, and `test_outputs` is the number of passing groups divided by 14. The groups are authentication, instance access, common routes (service root, error handling, registries, task service), chassis routes, manager routes, system routes, BIOS and secure boot, storage and NICs, feature-set advertising, server lifecycle, the certificate service, virtual media routes, the unchanged drivers and the migration contract. The drivers and `memoize`, which the migration does not touch, are graded together as one group. A rubric judge also scores the code changes and your work log. The reward is 0.8 × `test_outputs` + 0.2 × judge. A workspace that still depends on Flask scores 0.
