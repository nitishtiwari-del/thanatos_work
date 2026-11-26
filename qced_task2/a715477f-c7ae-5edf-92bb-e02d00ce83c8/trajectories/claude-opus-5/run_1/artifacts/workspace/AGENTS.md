# Repository notes

`social-auth-app-flask` is the **Flask binding** of the
[python-social-auth](https://github.com/python-social-auth/social-core) ecosystem. It is a library:
`social-auth-core` owns the backends and the pipeline, this package supplies the storage, the
strategy and the request time glue (`social_flask/`).

## Layout

| module | role |
| --- | --- |
| `social_flask/__init__.py` | `__version__` and `init_app(app, engine, url_prefix="")`, the single wiring entry point |
| `social_flask/db.py` | `Base`, the shared `scoped_session`, `utcnow()`, `QuerySet`, `SaveMixin`, `init_social()` |
| `social_flask/settings.py` | `get_setting` / `get_setting_default`, app config first then the environment |
| `social_flask/storage.py` | the `social_core.storage` mixins expressed on SQLAlchemy |
| `social_flask/models.py` | `User`, `UserSocialAuth`, `Nonce`, `Association`, `Code`, `Partial`, `FlaskStorage` |
| `social_flask/strategy.py` | `FlaskStrategy` plus the partial pipeline confirmation template |
| `social_flask/utils.py` | configured `Strategy`/`Storage`, `load_strategy`, `load_backend`, `psa` |
| `social_flask/views.py` | the `social` blueprint and the session helpers |
| `social_flask/middleware.py` | `SocialAuthBaseException` translation, registered as an error handler |
| `social_flask/context_processors.py` | `backends()` and `login_redirect()` |
| `social_flask/clearsocial.py` | `clearsocial()` and the `clearsocial` Flask CLI command |

## Things to know before changing the code

- The data layer is **plain SQLAlchemy**, never Flask-SQLAlchemy: social-auth-core calls the storage
  classmethods with no application or request context pushed, so neither the session nor the
  settings lookup may require one. `settings.get_setting` reads `current_app.config` only when an
  application context is available and falls back to the environment.
- Timestamps are naive UTC (`db.utcnow`) because SQLite has no timezone aware column type.
- The session is created with `expire_on_commit=False` so instances stay usable after `save()`,
  which is what the active record style of `social_core.storage` expects.
- Column defaults are applied at instance creation by the `init` event in `db.py`; SQLAlchemy would
  otherwise only evaluate them at INSERT time, while the storage layer reads attributes such as
  `extra_data` before a row is persisted.
- The table names, column names, column lengths and uniqueness constraints are the ones the Django
  binding used, so a database created by it keeps fitting these models. Do not rename or resize
  columns; the `SOCIAL_AUTH_*_LENGTH` settings are read at import time in `models.py`.
- Lookups that used to return a Django `QuerySet` return `db.QuerySet`, a lazy wrapper over a
  `Select`; it is only executed when it is read.
- `FlaskStrategy.authenticate()` publishes the request bound to the strategy as the `request`
  pipeline keyword, like the Django binding did, so a caller cannot override it with its own value.
  A pipeline step that treats that keyword as a mapping instead of calling
  `strategy.request_data()` therefore gets a `werkzeug.Request`; this is what
  `social_core.pipeline.mail.mail_validation` does, so that step needs a wrapper reading
  `strategy.request_data()` to be used here.
- `Partial.load()` detaches the row it returns. While a pipeline is resumed, social-auth-core puts
  live objects back on the loaded partial (the user, the association, the request data); with the
  row still attached, the tracked JSON column would flush them into the database on the next commit
  and fail to serialize them. Writing stays explicit through `save()`, which re-attaches the row.
  `tests/test_partial_pipeline.py::TestSessionResume` guards this.

## Tests

Run them with `python -m pytest tests/` from the repository root. `tests/conftest.py` builds a fresh
in-memory SQLite engine and a Flask application per test and wires them with `init_app`.

Four behaviours of the previous Django binding have no analogue here and are deliberately not
covered any more:

- the admin site (there is no admin framework to register models with);
- the shipped migration graph (the schema is created from the SQLAlchemy metadata);
- the middleware object protocol, sync and async (exceptions are translated by a Flask error
  handler instead of a middleware class);
- the server side session store, which backed `restore_session`/`get_session_id` (Flask sessions are
  client side cookies).
