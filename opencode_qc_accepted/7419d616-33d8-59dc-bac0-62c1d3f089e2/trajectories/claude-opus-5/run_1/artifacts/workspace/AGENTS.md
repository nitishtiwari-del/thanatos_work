# Pythontr API — what to know before changing it

A Starlette project: plain ASGI views, SQLAlchemy 2 models, an Alembic
schema.  It was migrated from Django 4.2 + Django REST Framework, and the
wire it answers on is the one the retired stack answered on, defects and
all.  **Nothing may import `django`, `rest_framework`, `captcha`,
`corsheaders` or `django_filters`.**

## Layout

| Where | What |
| --- | --- |
| `app/settings.py` | a plain module, read with `from app import settings` |
| `app/wire.py` | statuses, exceptions, error envelopes, JSON bytes, headers |
| `app/middleware.py` | the pipeline listed in `settings.MIDDLEWARE`, outermost first, and the technical pages |
| `app/routing.py` | the regular expressions a path is matched by, the view-set router, the format suffixes |
| `app/views.py` | the dispatch of a request: negotiation, identity, rules, handler, rendering |
| `app/serializers.py` | the fields a document is read and published through, built off the model columns |
| `app/db.py` | the engine, `new_session()`, `connections` and the declarative base |
| `core/models/` | one module per model, each re-exported from `core.models` |
| `core/pagination.py` | `paginate`, the page envelope |
| `migrations/` | `alembic upgrade head` builds the whole schema |

## Rules of the house

- **A session per request.** `APIView.handle` opens one and closes it in a
  `finally`; a handler reads it as `request.db` and a serializer as
  `self.context['session']`.
- **Sync code in a threadpool.** The ASGI entry reads the body, then runs
  the view with `run_in_threadpool`.  Never bridge the two models by
  blocking on a coroutine.
- **The wire lives in one place.** Statuses, body bytes and headers belong
  in `app.wire` and `app.middleware`, not in a route.
- **Messages.** The vocabulary of the HTTP layer is written out in Turkish
  where it is raised, because the retired framework shipped a compiled
  catalogue.  The project's own keys are *not* compiled: `locale/tr` and
  `locale/en` are `.po` sources only, so `app.translation.gettext` returns
  the key and the key is what reaches the client.
- **A column carries its own semantics** in `info`: `blank`, `editable`,
  `choices`, `email`, `image`, `upload_to`.  That is what makes a field
  required, nullable, blank-able or unique-checked, so change the column,
  not the serializer.
- **Table and column names are authoritative** (`core_user`,
  `django_content_type`, `authtoken_token`, …), as is the order of the
  columns.  `django_content_type` is numbered 1–15 and the seeded
  categories 1–17 by the initial revision; a comment's `content_type_id`
  points at those numbers (10 is an article, 11 a comment), so they may
  never be renumbered.

## Defects that are part of the contract

They were measured, they are documented and they are tested.  Do not
"fix" one without being asked:

- a slug is searched without excluding the row being written, so writing a
  row again moves its slug forward and back (`ali` → `ali-1` → `ali`);
- `paginate` cuts `?page=<n>` out of the previous link with a regular
  expression that takes the question mark with it;
- an empty article or slider collection answers `404 {"detail":
  "not_found"}`, and a deleted article stays listed;
- a key that is not there raises (500) on the article, slider and staff
  user detail routes, which never answer 404;
- `?me=` binds the caller object, so an anonymous caller raises;
- the page-visit serializer names `session_id` and `extra_data`, columns
  the table does not have, so every populated read and the `OPTIONS`
  metadata raise; `content_performance` averages a `time_spent` that was
  never added and raises too;
- `track_page_visit` reads a key off nothing when the address is loopback;
- `GET /api/user/reset-password/confirm/` calls a handler that wants two
  arguments;
- ownership is never enforced on a detail route, and `CookieTokenAuthentication`
  resolves a token against a user table that is not part of this schema.

## Working on it

```sh
pytest                 # 250-odd tests, sqlite behind the scenes
python -m pycodestyle --max-line-length=79 .   # and python -m pyflakes
alembic upgrade head   # build the schema of the configured database
gunicorn --worker-class uvicorn.workers.UvicornWorker app.main:app
```

`flake8` is pinned at `>=3.9.2,<3.10`, a release that cannot run on
Python 3.12, so lint it with the two libraries flake8 is made of —
`pycodestyle` (79 columns) and `pyflakes` — which both do.

The tests need the environment `app.settings` reads (`ALLOW_HOST`,
`DB_*`, `EMAIL_*`); `conftest.py` fills in defaults and hands every test
its own sqlite database, a `TestClient` and a few accounts.
