# Pythontr API repository notes

A Starlette API (no Django, no DRF, no pydantic) over SQLAlchemy 2, served by
`app.main:app` with gunicorn and a uvicorn worker. The schema is built by
`alembic upgrade head`, which also seeds the frozen content types and the
seventeen default categories.

## Layout

* `app/` the framework layer: `wire` and `middleware` own the shared status,
  header and body contract; `views`, `generics`, `router` and `serializers`
  carry the request pipeline; `parsers`, `fields`, `negotiation` and
  `browsable` implement the retired stack's wire behaviour; `security`,
  `validators`, `mail` and `debug` are the retired stack's own interfaces
  re-implemented.
* `core/` the data layer: SQLAlchemy models re-exported by `core.models`, the
  plain admin registry, the pagination envelope and the `wait_for_db` command.
* `recipe/`, `user/` the route modules.
* `migrations/` one consolidated Alembic revision.

## Tests

`pytest` drives `app.main:app` over ASGI through `conftest.py`, against a
sqlite database the revision builds per test. Test mode is selected the way
the retired stack's runner selected it: `'test'` in `sys.argv`, which also
switches pagination off. `pytest` and `flake8` are the dev requirements.

## Behavioural notes worth keeping

* The retired framework's own vocabulary is Turkish (`locale` ships `.po`
  sources only); the project's own message keys were never compiled and reach
  the client as the key itself.
* The wire contract lives in `app.wire` and `app.middleware`: security,
  frame and language headers, `Vary` folding, `Allow` stamping, the compact
  JSON bodies and the technical 404/500 pages.
* Content types 1..15 are frozen (an article comment is 10, a reply is 11)
  and the seeded categories all carry a NULL `sort`.
* Slugs are derived on save and the search includes the row being written,
  so saving a row again moves its slug forward.
* Several preserved defects are intentional: `track_page_visit` raises for a
  loopback address, the page-visit document names columns the table lacks,
  and content performance averages a column that was never added.
* `User.save(session)` derives the slug (and the pbkdf2 hash has 600000
  iterations, a 22-character salt); `new_session().get(User, id)` loads an
  account and every model exposes `pk` beside `id`.
* `user.utils.get_time_based_stats` is dead code kept under its public name;
  nothing on the request path imports `user.utils`.
* `core.admin` exposes `ModelAdmin`, `REGISTRY`, `register`,
  `registered_models` and `find` as plain module names; it has no HTTP
  surface.
* flake8 3.9.2 cannot start on Python 3.12 with a modern `importlib_metadata`
  (`EntryPoints` lost `.get`); the wheelhouse ships no older copy, so
  `pycodestyle` (with the repo `.flake8` exclusions) is the lint check.
