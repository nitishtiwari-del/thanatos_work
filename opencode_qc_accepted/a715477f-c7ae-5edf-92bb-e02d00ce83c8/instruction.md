# Port the Python Social Auth framework binding from Django 5.2 to Flask 3.0

This repository is `social-auth-app-django`: the **Django binding** of the `python-social-auth`
ecosystem. It is a library, not an application — `social-auth-core` owns the OAuth/OpenID/SAML
backends and the authentication pipeline, and this package supplies the three things core needs from
a host framework: a *storage* layer (models plus the `social_core.storage` mixins), a *strategy*
(settings, session, request and template access) and the *request-time glue* (login/complete/
disconnect endpoints, exception translation, template context, a data-cleanup command). Today all of
that lives in `social_django/`: the models are `django.db.models.Model` subclasses with a shipped
migration graph, the strategy wraps `HttpRequest`/`QueryDict`, the endpoints are a `urls.py` plus
function views, errors are translated by a `process_exception` middleware, and the test project is
driven by `tests/settings.py` with `DJANGO_SETTINGS_MODULE`.

Your job is to re-express the same binding for **Flask 3.0 with a SQLAlchemy 2.0 data layer**, as a
package named `social_flask`, keeping the observable contract: the same storage and strategy
behaviour that `social-auth-core` calls into, the same stored table and column shape, the same
endpoint semantics and the same error behaviour. This is a port, not a redesign.

## Working environment and offline rules

The container has no internet access. Every dependency you need is already resolved into an
image-owned cache at `/opt/wheelhouse`, and `PIP_NO_INDEX=1` plus `PIP_FIND_LINKS=/opt/wheelhouse`
are exported, so `pip install flask sqlalchemy blinker pytest` resolves entirely offline. A
`pip install` that reaches for an index, or for a distribution that is not in the cache, will fail.

Run the suite with `python -m pytest tests/` from the repository root; `python -m compileall
social_flask` is a quick structural check while you work.

## Target stack and pins

The cache holds exactly these versions, and they are the ones the graded run installs:

```
Flask==3.1.3
SQLAlchemy==2.0.55
blinker==1.9.0
social-auth-core==5.2.0
pytest==8.4.2
```

- In `pyproject.toml`, declare the runtime dependencies as `Flask>=3.0`, `SQLAlchemy>=2.0` and `blinker`, keep `social-auth-core>=5.0.0,<6.0.0`, and remove the `Django>=5.2` and `asgiref>=3.8.1` requirements.
- Replace the `Framework :: Django` / `Framework :: Django :: 5.2` / `Framework :: Django :: 6.0` trove classifiers with `Framework :: Flask`, and drop `django-stubs`, `django-stubs-ext` and the `mypy_django_plugin` wiring from the dev dependency group and the tool configuration.
- `[tool.setuptools].packages` must name the new package, and the package data must keep `py.typed` and the package's HTML templates.
- Configure pytest as the test runner in `pyproject.toml` (`[tool.pytest.ini_options]` with `testpaths`), and point `tox.ini` at a Flask environment running `pytest` instead of `manage.py test`.
- Keep the distribution's BSD-3-Clause licence and the existing `LICENSE` file exactly as they are, and keep the version number unchanged.

## Django machinery that must disappear

No module under the binding package or under `tests/` may import `django` or reference
`DJANGO_SETTINGS_MODULE` afterwards, and nothing may depend on a Django settings module, app
registry, migration framework, admin site or management-command framework.

- Delete the whole `social_django/` package — app config, admin registration, custom model fields, managers, the migration graph, the URL conf, the middleware and the management command — and `manage.py`.
- Delete the Django test project wiring: `tests/settings.py` and `tests/urls.py`.
- Schema creation must come from SQLAlchemy metadata rather than a shipped migrations package.

## Interfaces the rest of the code base relies on

Everything listed here is imported or called from outside the package — by the hosting application,
by `social-auth-core`, or by the test suite — so the module paths, names and behaviour must exist.

### `social_flask` (package root)

```python
__version__                                          # a str; the installed distribution version
def init_app(app, engine, url_prefix: str = "") -> None
```

The distribution is published as `social-auth-app-flask`, and `__version__` reports that
distribution's version. The graded run imports the package straight off the path without
installing it, so `__version__` must still be a `str` when no distribution metadata is present:
resolve it defensively and fall back to a placeholder string instead of raising at import time.

`init_app` is the single wiring entry point: it binds the shared session to `engine`, creates the
missing tables, registers the authentication blueprint under `url_prefix`, registers the exception
handler, registers the template context processors, registers the cleanup CLI command, records the
engine on `app.extensions` under the key `social_flask_engine`, and installs a default strategy so
that `social-auth-core` code paths which instantiate a backend with no arguments still work.

### `social_flask.db`

The SQLAlchemy foundation that replaces Django's `settings.DATABASES`, app registry and `Model.objects`:

```python
class Base(DeclarativeBase): ...     # the single declarative base every model is mapped on
session                              # a sqlalchemy.orm.scoped_session every layer reads and writes through
def utcnow(): ...                    # naive UTC datetime
class QuerySet:                      # lazy wrapper over a Select
    __init__(statement), __iter__, __len__, __getitem__,
    count(), first(), exists(), delete()
class SaveMixin:                     # active-record helpers social-auth-core calls on instances
    save()                           # persists and returns the instance
    delete()
def init_social(app, engine) -> None # binds `session` to the engine and creates the tables
```

Plain SQLAlchemy, not Flask-SQLAlchemy: `social-auth-core` calls storage classmethods outside any
application or request context, so the session must not require one. `utcnow()` returns a *naive*
UTC datetime because SQLite has no timezone-aware column type and stored timestamps must compare
consistently in and out of the database.

### `social_flask.settings`

```python
def get_setting(name): ...                   # from the app config, then the environment, else KeyError
def get_setting_default(name, default=None): ...
```

Both must work without an application context.

### `social_flask.storage`

The `social_core.storage` mixins, re-expressed on SQLAlchemy:
`FlaskUserMixin`, `FlaskNonceMixin`, `FlaskAssociationMixin`, `FlaskCodeMixin`,
`FlaskPartialMixin` and `BaseFlaskStorage`. Their classmethod surface is the one
`social-auth-core` calls — `changed`, `set_extra_data`, `allowed_to_disconnect`, `disconnect`,
`username_field`, `user_exists`, `get_username`, `create_user`, `filter_users`,
`filter_active_users`, `active_users_filter`, `get_user`, `get_users_by_email`, `get_social_auth`,
`get_social_auth_for_user`, `create_social_auth`, `use`, `get`, `delete`, `store`, `remove`,
`get_code`, `load`, `destroy` — and the ones that returned a Django `QuerySet` must return the
`QuerySet` wrapper above.

### `social_flask.models`

```python
class User(Base, SaveMixin):                 # the default user model, used when none is configured
    __tablename__ = "social_auth_user"
    USERNAME_FIELD = "username"
    EMAIL_FIELD = "email"
    id: int                                  # primary key
    username: str                            # unique, SOCIAL_AUTH_USERNAME_LENGTH (default 150)
    email: str                               # SOCIAL_AUTH_EMAIL_LENGTH (default 254), defaults to ""
    password: str                            # 128 characters, defaults to ""
    is_active: bool                          # defaults to True
    first_name: str                          # 150 characters, defaults to ""
    last_name: str                           # 150 characters, defaults to ""
    social_auth: list[UserSocialAuth]        # the reverse side of the association's user_id
    def __str__(self) -> str: ...            # the username
    @property
    def is_authenticated(self) -> bool: ...  # always true for a persisted user
    def has_usable_password(self) -> bool: ...   # true when password is non-empty
    @classmethod
    def create_user(cls, username, email=None, password=None, **extra_fields): ...

AbstractUserSocialAuth   # model-level behaviour: get_social_auth, username_max_length, user_model
UserSocialAuth           # the association model
Nonce, Association, Code, Partial
FlaskStorage             # BaseFlaskStorage bound to the concrete models, plus is_integrity_error
```

`User.create_user` is a classmethod on the model itself, distinct from the storage classmethod of the
same name: it constructs the instance, persists it through `SaveMixin.save()` and returns it, turning
a `None` email or password into the empty string. Any remaining keyword in `**extra_fields` is set as
a column on the model, so a caller may pass `first_name` or `last_name` the same way it passes
`username`, and a keyword that is not a column raises `TypeError`. `AbstractUserSocialAuth.user_model()`
resolves `SOCIAL_AUTH_USER_MODEL` through `social_core.utils.module_member` and falls back to this
`User` when the setting is absent, which is what makes `username_field()` read `USERNAME_FIELD` and
`username_max_length()` read that column's length.

The stored schema must stay the Django schema, column for column, because an existing database
created by the Django binding has to keep fitting the ported models:

| table | columns |
| --- | --- |
| `social_auth_user` | `id` integer primary key; `username` 150, unique; `email` 254; `password` 128; `is_active` boolean; `first_name` 150; `last_name` 150 |
| `social_auth_usersocialauth` | `id`; `user_id` foreign key to `social_auth_user.id` with `ON DELETE CASCADE`; `provider` 32; `uid` 255, indexed; `extra_data` JSON; `created` and `modified` datetimes; unique over `(provider, uid)` |
| `social_auth_nonce` | `server_url` 255; `timestamp` integer; `salt` 65; unique over `(server_url, timestamp, salt)` |
| `social_auth_association` | `server_url` 255; `handle` 255; `secret` 255; `issued` and `lifetime` integers; `assoc_type` 64; unique over `(server_url, handle)` |
| `social_auth_code` | `email` 254; `code` 32, indexed; `verified` boolean; `timestamp` indexed; unique over `(code, email)` |
| `social_auth_partial` | `token` 32, indexed; `next_step` small integer; `backend` 32; `data` JSON; `timestamp` indexed; no unique constraint |

The lengths marked above stay configurable through the `SOCIAL_AUTH_*_LENGTH` settings, read at
module level, with the same defaults (uid 255, email 254, username 150, nonce and association server
URLs 255, association handle 255). `extra_data` and partial `data` are JSON columns whose in-place
mutations must be tracked.

### `social_flask.strategy`

```python
class FlaskTemplateStrategy(BaseTemplateStrategy): ...   # render_template / render_template_string
class FlaskStrategy(BaseStrategy):
    DEFAULT_TEMPLATE_STRATEGY = FlaskTemplateStrategy
    def __init__(self, storage, request=None, tpl=None): ...
PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER            # the hidden nonce field name
```

### `social_flask.utils`

```python
REDIRECT_FIELD_NAME = "next"
Strategy, Storage                 # the configured classes, resolved from settings
def load_strategy(request=None): ...
def load_backend(strategy, name, redirect_uri): ...
def psa(redirect_uri=None, load_strategy=load_strategy): ...   # view decorator
```

`load_strategy(request=None)` falls back to the ambient Flask request when it is given none, and
leaves the strategy's request unset outside a request context. Before calling the view it wraps,
`psa` publishes the loaded strategy on `flask.g` as `social_strategy`, mirrors it as
`flask.g.strategy`, and publishes the resolved backend as `flask.g.backend`.

### `social_flask.views`

A `flask.Blueprint` named `social` exposing the endpoints `social.begin`, `social.complete`,
`social.disconnect` and `social.disconnect_individual`, plus `login_user(user)`,
`get_current_user()`, `set_session_expiry(session_expiry)` and
`get_session_timeout(social_user, enable_session_expiration=False, max_session_length=None)`.
`login_user` writes the user's primary key into the session as text, and `get_current_user()`
coerces that text back to look the user up.

### `social_flask.middleware`

```python
def raise_exception(strategy, backend) -> bool
def get_message(exception) -> str
def get_redirect_uri(strategy, backend) -> str | None
def social_auth_exception_handler(exception)
def register_exception_handler(app) -> None
```

### `social_flask.context_processors`

`backends()` and `login_redirect()`, both returning a mapping suitable for
`app.context_processor`.

### `social_flask.clearsocial`

`clearsocial(age_days: int = 14)` and `register_cli(app)`, replacing the Django management command.

## Behaviour contract to preserve

### Models and the data layer

- Every model is mapped on one declarative base and one `MetaData`, so a single `create_all` builds the whole schema; timestamp columns store naive UTC values.
- `save()` persists the instance and returns it; `delete()` removes the row; `extra_data` and partial `data` default to an empty mapping rather than `None`.
- An association renders as its user, and an association exposes the user it belongs to through a relationship.
- `UserSocialAuth.get_social_auth(provider, uid)` returns the matching association or `None`, and coerces a non-string `uid` to text before looking it up, because `uid` is stored as text.
- `UserSocialAuth.create_social_auth(user, uid, provider)` stores the uid as text.
- `UserSocialAuth.get_social_auth_for_user(user, provider=None, id=None)` returns a lazy result filtered by the arguments that were supplied.
- A user object does not grow a `social_user` shortcut outside the pipeline: reading it raises `AttributeError`.

### User storage

- `username_field()` is the configured user model's `USERNAME_FIELD`, defaulting to `"username"`, and `username_max_length()` is that column's length.
- `user_exists(**kwargs)` and `get_username(user)` work through the configured username field.
- `get_user(pk=...)` returns the active user with that primary key, or `None` when there is no exactly-one match.
- `create_user(...)` creates the user through the configured user model, renaming a `username` keyword to the configured username field; a duplicate, or any integrity error raised underneath, must surface as `social_core.exceptions.AuthAlreadyAssociated` with the session rolled back, never as a raw database error.
- `get_users_by_email(email)` matches case-insensitively and applies the active-users filter, which is configurable through `SOCIAL_AUTH_ACTIVE_USERS_FILTER` and defaults to `{"is_active": True}`.
- `changed(user)` flushes a mutated user, and `set_extra_data()` persists the payload only when core reports that it changed.
- `disconnect(entry)` deletes the entry it is given.
- `allowed_to_disconnect(user, backend_name, association_id=None)` is true when the user has a usable password or still has another association, where "another" means a different id when an `association_id` is given and a different provider otherwise.
- `FlaskStorage` binds `user`, `nonce`, `association`, `code` and `partial` to the concrete models, and `is_integrity_error` recognises the SQLAlchemy integrity error and nothing else.

### Nonce, association, code and partial storage

- `Nonce.use(server_url, timestamp, salt)` returns `True` and stores the row the first time, `False` afterwards; a different salt is a different nonce. `Nonce.get(server_url, salt)` and `Nonce.delete(nonce)` round-trip.
- `Association.store(server_url, association)` stores the secret base64-encoded and updates the existing row for that `(server_url, handle)` instead of inserting a second one. `Association.get(**kwargs)` returns a lazy result, `Association.remove(ids)` deletes only the named rows, and `Association.oids(...)` yields `(id, association)` pairs newest-issued first, honouring an optional handle filter.
- `Code.get_code(code)` and `Partial.load(token)` return the row or `None`; `Partial.destroy(token)` is a no-op for an unknown token.
- The whole chain must work through `social_core.store.OpenIdStore`: storing and retrieving an association, dropping an expired one on read, preferring the most recently issued one, rejecting a replayed nonce and rejecting one whose timestamp skew is too large.

### Strategy

- `request_path`, `request_host`, `request_port`, `request_is_secure`, `request_get`, `request_post` and `request_data` read the live Flask request; form and query data are returned as `werkzeug.datastructures.MultiDict`. `request_data()` merges query and form; `request_data(merge=False)` returns only the side matching the request method. The merge keeps both sides with the query string first, so a key present on both sides lists its query value before its form value and reads back as the query value.
- `build_absolute_uri(path=None)` resolves against the request root, and returns the path unchanged when there is no request. Called with no path, or with `"/"`, it is the request root itself and never the path of the request in hand.
- With no request bound, the strategy still constructs: `request` is `None`, `request_data()` is empty, `request_host()` is `None`, and the session is a plain dict rather than the Flask session.
- `get_setting(name)` reads the application config, coerces a `*_URL` setting to text so a lazily evaluated value is usable, and raises `KeyError` for an unknown name.
- `session_get`, `session_set`, `session_pop` and `session_setdefault` behave like the Django binding's, and marking the session modified must not require a request.
- `random_string()` returns a fresh 12-character string by default and honours an explicit length.
- `to_session_value` flattens a `MultiDict` to a plain dict and reduces a mapped instance to `{"pk": ..., "ctype": "<dotted model path>"}`; `from_session_value` loads that instance back and passes anything else through unchanged.
- `render_html(tpl=...)` renders a template, `render_html(html=...)` renders a string, giving neither raises `ValueError`, and `html(content)` returns a `text/html` Flask response.
- `authenticate(backend, ...)` runs the backend pipeline and records the authenticating backend's dotted path on the returned user. A `request` passed by the caller reaches the backend as given, overriding the one the strategy was built with.
- `clean_authenticate_args(*args)` moves a positional request into the keyword arguments and always yields a `request` keyword: called with no arguments it returns the empty positional tuple together with the strategy's own bound request, which is `None` when none is bound.
- `get_language()` returns the configured language code, defaulting to `en-us`.

### External partial-pipeline resume

- `partial_pipeline_external_resume_confirmation(backend, partial, request_data)` renders a confirmation form carrying a freshly generated nonce, stores that nonce in the session under core's pending-confirmation key, names the confirmation field from the backend's `PARTIAL_PIPELINE_EXTERNAL_RESUME_CONFIRMATION_PARAMETER` setting, and never echoes the partial token or the verification code into the page. With no request it returns `None`.
- `partial_pipeline_external_resume_confirmed(backend, request_data)` is true only for a POST that carries the configured confirmation parameter together with a nonce equal to the stored one. A GET, a missing parameter, a missing nonce, a wrong nonce or no request at all must all be false.

### Endpoints

- `social.begin` accepts POST only, redirects to the provider, and answers `404` for an unknown backend; a GET answers `405`.
- `social.complete` accepts GET and POST, completes the pipeline, attaches the authenticated user to the session and redirects to the configured login-redirect URL. An unusable computed session length must not break the response: fall back to the platform default.
- `social.disconnect` and `social.disconnect_individual` accept POST only, answer `401` when nobody is logged in, and otherwise remove the association — all of them for a backend, or exactly the one named by `association_id`.
- `login_user` / `get_current_user` round-trip the user through the session, and `get_current_user()` is `None` with no session. `set_session_expiry(None)` leaves the session non-permanent; a number makes it permanent with that lifetime.
- `get_session_timeout` keeps the Django binding's decision table: with expiration disabled the provider's value is ignored and only an explicit maximum (including `0`) is used; with it enabled the provider's value is used when there is no maximum, the maximum when the provider gave none, the smaller of the two when both exist, and `None` when neither exists.

### Exception translation

- A `social_core.exceptions.SocialAuthBaseException` raised while serving a request becomes a flashed message plus a redirect to the login-error URL, which may be overridden per backend.
- With no login-error URL configured, or with raising enabled — which defaults to the application's debug flag and may be overridden globally or per backend — the exception propagates unchanged.
- When the message channel is unavailable the message and backend name move into the redirect URL's query string instead of being lost.
- The failure is logged through core's logger; it is never swallowed silently.

### Template context

- `login_redirect()` returns `REDIRECT_FIELD_NAME`, `REDIRECT_FIELD_VALUE` and `REDIRECT_QUERYSTRING`, reading the target from the form on a POST and from the query string otherwise, percent-encoding it, and yielding `None` plus an empty query string when there is none or when the request body is malformed.
- `backends()` returns the lazily evaluated `user_backends_data` for the current user against the configured `AUTHENTICATION_BACKENDS`, so the work happens only if a template actually reads it.

### Data cleanup

- `clearsocial()` removes unverified codes and partials older than its age window, keeps verified codes and keeps anything newer, and the window is a parameter whose default is 14 days. The same work is reachable as a Flask CLI command named `clearsocial`.

### Exact names and literals the suite asserts

The graded suite reads the following by name, so they must match character for character:

- The distribution is published as `social-auth-app-flask`.
- `social_flask.views.social_auth` is the blueprint object, and it is constructed with
  `template_folder="templates"` so the package serves its own templates.
- The blueprint's URL rules are exactly `/login/<string:backend>`, `/complete/<string:backend>`,
  `/disconnect/<string:backend>` and `/disconnect/<string:backend>/<int:association_id>`.
- `social_flask.views.SESSION_USER_KEY` is `"_user_id"`, and that is the session key `login_user` writes.
- `init_app` records the engine on `app.extensions` under the key `"social_flask_engine"`.
- `psa` publishes `flask.g.social_strategy`, `flask.g.strategy` and `flask.g.backend`.
- `social_flask.strategy.PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER` is
  `"partial_pipeline_confirm_nonce"` — the form field that carries the confirmation nonce back.
- The resume confirmation template ships inside the package at
  `social_flask/templates/social_flask/partial_pipeline_external_resume.html`, and
  `social_flask.strategy.RESUME_CONFIRMATION_TEMPLATE` names it as
  `"social_flask/partial_pipeline_external_resume.html"`.
- The confirmation form submits the confirmation parameter with the value `"1"`, and its nonce is a
  freshly generated 32-character string — `random_string(32)`, not the 12-character default.
- `render_html()` called with neither `tpl` nor `html` raises
  `ValueError("Missing template or html parameters")`.

## Repository tests

The repository's own test suite under `tests/` must be ported, not dropped: express it with pytest
instead of the Django test runner, keep every assertion that still applies to the target stack, and
re-target the fixtures onto Flask and SQLAlchemy. Where a Django-only behaviour genuinely has no
analogue in the port — the admin site, the migration graph, the middleware object protocol, the
server-side session store — scope it out explicitly and record why. Never make a test pass by
special-casing a value, a test name or an expected string. The repository suite is not what measures
your work, but it must stay meaningful.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Declare the target dependencies with the constraints given above (`Flask>=3.0`, `SQLAlchemy>=2.0`,
  `blinker`, `social-auth-core>=5.0.0,<6.0.0`); do not narrow them to a single version in
  `pyproject.toml`. The graded environment is what installs the exact versions listed under
  "Target stack and pins", so the manifest states floors and the environment supplies the pins.
- Update build, container and deployment files so they start the application on the new stack.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- When tests fail, fix the code rather than the tests.
- Read a failure and the source behind it before editing, so every change answers a cause you have
  actually diagnosed rather than a guess.
- Work offline using only the local package cache; never download packages or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.
- Do not change `social-auth-core` behaviour or vendor any part of it; it stays an external dependency and the port adapts to its contracts, not the reverse.
- Keep the stored table names, column names, column lengths and uniqueness constraints as they are, so an existing database created by the Django binding still fits the ported models.
- Keep the storage classmethods usable with no Flask application or request context pushed, because `social-auth-core` calls them that way.
- Do not introduce Flask-SQLAlchemy or any other framework-coupled ORM wrapper; the data layer is plain SQLAlchemy 2.0.

## Scoring

Your submission is graded by a frozen behaviour suite plus an LLM rubric judge.

The behaviour suite is split into 21 equally weighted areas covering the declarative mapping and its
column contract, the active-record helpers and the default user model, association lookups, data
cleanup, user storage, nonce storage, association storage, code and partial storage, the OpenID
store integration, the strategy's request surface and identity, settings and session handling,
templating and authentication, external partial-pipeline confirmation, the blueprint endpoints,
session-timeout maths, exception translation, the template context processors, and the migration
contract itself (dependencies, Django removal, the target stack surface and the stored schema). Each
area holds only tests of its own subject. An area counts only when every test in it passes, so
`test_outputs` is the number of passing areas divided by 21. Because an area is all-or-nothing, a
single public member left unimplemented can cost every area whose fixtures use it; the interfaces
and behaviour contract above list everything the suite relies on.

The judge applies 46 rules, each answered yes or no on its own and each weighted the same, so `judge`
is the number answered yes divided by 46. All of them are decided from the diff of your work; none
read your trajectory. Every rule restates something already
required above — the target stack and pins, the Django machinery that must disappear, the listed
interfaces, the behaviour contract, or the working rules — so there is nothing to satisfy beyond this
instruction.

The final reward is `0.8 * test_outputs + 0.2 * judge`. A workspace that still ships Django — any
surviving `social_django` module, `manage.py`, Django import, or Django runtime requirement in
`pyproject.toml` — fails every area, so `test_outputs` is exactly `0.0`.

- Behaviour: passed groups / 21; each of the 21 behaviour groups weighs the same, and a group passes only when all of its checks pass.
- An unchanged or empty repository scores 0. Infrastructure failures are verifier errors (ungraded), not 0.
