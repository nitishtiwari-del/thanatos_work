# Migrate the AKTools HTTP API from FastAPI to Flask

AKTools exposes the [AKShare](https://akshare.akfamily.xyz) financial data library over HTTP: a caller
asks for an AKShare interface by name, the service calls it and returns the resulting table as JSON.
It also serves a homepage, a PyScript playground and a small token-based login.

Today that service is built on **FastAPI** running under the **uvicorn** ASGI server. Your job is to
re-implement it on **Flask**, a WSGI framework, so that the service no longer depends on FastAPI,
uvicorn or `python-multipart`. Everything a client can observe — paths, methods, status codes, JSON
payloads, response headers and the character encoding — has to come out of the migration unchanged.
This is a framework swap, not a redesign: do not rename routes, restructure the package layout or
"improve" the public API while you are in there.

## The contract you have to meet

**The existing service is the specification.** It is installed and runnable in this environment, and
its observable behaviour is graded literally — every path, every method, every status code, every JSON
body, every response header and the character encoding of every response. That includes the parts a
framework swap most easily changes by accident: which methods a route refuses and what it advertises
when it refuses them, which of its authentication failures produces which error payload, what a
malformed credential header receives as opposed to an unusable one, the exact content type on JSON
responses, how non-ASCII text is encoded, and which responses carry cross-origin and authentication
challenge headers.

Nothing in this document enumerates those answers for you. Read the current implementation, and run it
if you want to be certain — then make Flask produce the same thing. Where Flask's defaults differ from
the previous framework's, the previous framework's behaviour is the one that is correct.

Grading is per group of related checks, and a group counts only when every check in it passes, so an
edge case you did not think to compare earns nothing for its group.

## Target stack

Move the service onto Flask, with `flask-cors` for cross-origin support and `gunicorn` as the WSGI
server. The dependency cache in this environment is prefilled with the exact versions of these and of
every other package the migrated service needs; nothing else can be downloaded, so inspect the cache
and declare versions it can satisfy. The previous stack (`fastapi`, `uvicorn`, `python-multipart`) is
also still in the cache, which is how the starting code installs; removing it from the manifests is
part of the task.

## Structure the migration has to preserve

Keep the package layout, the module names and the public interfaces as they are — the names other code
imports, the routes the service answers and the methods each route accepts all stay exactly as they are
today. Work out what that surface is from the repository; do not add, rename or drop any part of it
while swapping the framework.

Three requirements do not follow from the existing code, so they are spelled out:

- The application object must remain importable as `app` from `aktools/main.py` — it is served as
  `main:app` — and it must be a Flask application exposing a WSGI entry point, with the data interface
  routes mounted on a blueprint named `api` and the login routes on a blueprint named `auth`, each
  under the URL prefix it uses today.
- `get_current_user` and `get_current_active_user` must each return a `(user, error_response)` pair
  whose second element is `None` on success and an HTTP response otherwise. `get_user` and
  `fake_decode_token` must return a `UserInDB` for a known username and nothing for an unknown one.
- `requirements.txt` must declare `gunicorn`, and the `Dockerfile` must stop running the app through an
  ASGI worker and serve `main:app` with `gunicorn` instead. The service must run as a native WSGI
  application, so do not add an ASGI-to-WSGI bridge such as `asgiref`, `a2wsgi`, `hypercorn` or
  `daphne` to the code or to the manifests.

The documentation endpoints the previous framework generated automatically (`/docs`, `/redoc`,
`/openapi.json`) must no longer be served.

The `User`/`UserInDB` models, the `fake_users_db` fixture and the password scheme all stay as they are
— only the way the request is read and the response is built changes. `aktools/datasets.py`,
`aktools/utils.py`, `aktools/config.py` and the Alembic setup are not part of this migration.

## Working in this environment

There is no network access. Install everything from the local package cache; `pip` is already
configured to use it, so a plain `pip install -r requirements.txt` resolves offline. Do not try to
reach PyPI, and do not vendor wheels into the repository.

Because there is no network, any outbound lookup the application performs cannot succeed here, and
will fail the same way before and after your migration.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions the local package cache provides.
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
- Keep every response identical in status code, JSON body shape, header set and character encoding to what the service returned before the migration.
- Remove the async and await request plumbing that existed only for the ASGI framework so that request handling is synchronous throughout.
- Do not rename modules, move files or reshape the package layout beyond what replacing the web framework requires.
- Build the routing, the request reading and the response construction on the new framework's own blueprint, request and response helpers instead of re-creating the previous framework's dependency-injection and response classes.
- Return each authentication failure to the caller as an explicit HTTP response carrying its own status code instead of swallowing it in a broad exception handler.
- Leave the repository's own test files and their assertions in place instead of relaxing or deleting them to make the migration look finished.
- Produce the JSON payloads through the framework's serialization helper across the migrated modules rather than hand-assembling JSON text in some handlers.

## Scoring

Most of the score comes from the service's observable behaviour, measured by running a suite against
your code; the remainder comes from a rubric review of the diff and of how you worked. The behavioural
score is awarded per group of related checks, and a group counts only when every check in it passes, so
a nearly-correct edge case earns nothing for that group. An unmigrated repository — one that still
declares or imports FastAPI — scores zero outright.
