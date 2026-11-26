# TRUTH — social-app-django: Django 5.2 → Flask 3.0 + SQLAlchemy 2.0

Private notes for graders and QC. Never shipped to the agent.

## Provenance

| | |
|---|---|
| Fork | https://github.com/Zahgon/social-app-django (branch `master`) |
| Parent (upstream) | https://github.com/python-social-auth/social-app-django |
| Base commit (`metadata.base_commit`) | `4544f6ba7a15aca2412fde34760be551a598630e` — "chore(deps): update github/codeql-action action to v4.37.9 (#1073)", distribution version `6.0.1` |
| Reference / golden commit (`metadata.golden_commit`, `metadata.reference_commit`) | `4ec032776ab8c87e348bdcbda8023cfc4a094a8a` — "Migrated from Django 5.2 to Flask 3.0" |
| Ahead commits | 1 (the single migration commit above) |
| Patch stats | 71 files changed, 1790 insertions(+), 2431 deletions(-) |
| Licence | upstream BSD-3-Clause; `LICENSE` untouched by the gold patch, and the bundle ships no licence of its own |

`solution/fix.patch` is the squashed `git diff base..reference`, applied verbatim by
`solution/solve.sh` with `git apply`. It is the authentic upstream fork commit; it was not edited for
this task. Applying it to a clean checkout of the base commit reproduces the reference tree exactly
(verified byte-for-byte, modulo `__pycache__`).

## What the reference fix does, per area

**Package rename and wiring.** The whole `social_django/` package is deleted and a `social_flask/`
package is created. `social_flask/__init__.py` exposes `__version__` (read from the installed
distribution metadata with a `PackageNotFoundError` fallback) and one wiring entry point,
`init_app(app, engine, url_prefix="")`, which binds the session, creates the tables, registers the
blueprint, the error handler, the two context processors and the CLI command, and finally sets
`social_core.registry.REGISTRY.default_strategy` so that core code paths constructing a backend with
no arguments still get a usable strategy. `manage.py` is deleted.

**Data layer.** `social_flask/db.py` (new) replaces Django's `settings.DATABASES`, app registry and
`Model.objects`: a `DeclarativeBase` subclass `Base`, a module-level
`scoped_session(sessionmaker(future=True, expire_on_commit=False))` called `session`, `utcnow()`
(naive UTC, because SQLite drops `tzinfo`), a `QuerySet` wrapper over a `Select` exposing the subset
of the Django QuerySet API that `social-core` touches (`__iter__`, `__len__`, `__getitem__`,
`count`, `first`, `exists`, `delete`), a `SaveMixin` providing the active-record `save()`/`delete()`
that core calls on model instances, and `init_social(app, engine)`. Deliberately *plain*
SQLAlchemy rather than Flask-SQLAlchemy, because `social-core` calls storage classmethods outside
any application or request context.

**Settings.** `social_flask/settings.py` (new) replaces `django.conf.settings` with
`get_setting(name)` / `get_setting_default(name, default=None)`, which read `current_app.config`,
fall back to `os.environ`, and tolerate the absence of an app context by treating the config as
empty.

**Storage.** `social_flask/storage.py` rewrites the `social_core.storage` mixins on SQLAlchemy:
`FlaskUserMixin`, `FlaskNonceMixin`, `FlaskAssociationMixin`, `FlaskCodeMixin`,
`FlaskPartialMixin`, `BaseFlaskStorage`. Django `QuerySet` returns become `QuerySet(select(...))`,
`User.objects.filter(...)` becomes `select(...).filter_by(...)`, `__iexact` becomes `.ilike(...)`,
and `django.db.IntegrityError` becomes `sqlalchemy.exc.IntegrityError` — with
`create_user` rolling the session back before re-raising as `AuthAlreadyAssociated`.

**Models.** `social_flask/models.py` rewrites the five models as SQLAlchemy 2.0 declarative models
on `Base`, keeping the Django table names and column shapes (`social_auth_usersocialauth`,
`social_auth_nonce`, `social_auth_association`, `social_auth_code`, `social_auth_partial`), the
`(provider, uid)` / `(server_url, timestamp, salt)` / `(server_url, handle)` / `(email, code)`
unique constraints and the `SOCIAL_AUTH_*_LENGTH` configurable column lengths. `JSONField` becomes
`MutableDict.as_mutable(JSON)` so in-place mutation is tracked; `AUTH_USER_MODEL` becomes a
`User` model shipped as the default plus a `SOCIAL_AUTH_USER_MODEL` dotted-path override resolved
with `module_member`; `social_django.managers.UserSocialAuthManager` collapses into the
`AbstractUserSocialAuth` classmethods; `FlaskStorage.is_integrity_error` checks the SQLAlchemy error.
`social_django/fields.py`, `config.py`, `apps.py`, `admin.py`, `managers.py` and the whole
17-migration graph disappear.

**Strategy.** `social_flask/strategy.py` swaps `HttpRequest`/`QueryDict` for the Flask request and
`werkzeug.datastructures.MultiDict`, `django.shortcuts.redirect`/`render` for `flask.redirect`/
`render_template`/`render_template_string`, and `HttpResponse` for `flask.Response`. The session is
the Flask session when a request is bound and a plain dict otherwise, so core can drive the strategy
outside requests. `to_session_value` reduces a mapped instance to
`{"pk": ..., "ctype": "<dotted model path>"}` (replacing Django's `ContentType` primary key) and
`from_session_value` resolves it with `module_member` plus `session.get`. The external
partial-pipeline resume confirmation keeps its nonce handshake and its template.

**Request glue.** `social_flask/views.py` becomes a `flask.Blueprint` named `social` with the
endpoints `begin`, `complete`, `disconnect` and `disconnect_individual`, replacing
`social_django/urls.py`. `django.contrib.auth.login` becomes `login_user()` writing `_user_id` into
the Flask session, `request.user` becomes `get_current_user()`, and `SessionBase.set_expiry` becomes
`set_session_expiry()` driving `permanent_session_lifetime` / `session.permanent`.
`get_session_timeout` is carried over unchanged, including its `OverflowError` fallback.
`social_flask/middleware.py` replaces the `SocialAuthExceptionMiddleware.process_exception` hook with
`social_auth_exception_handler` plus `register_exception_handler(app)` using
`app.register_error_handler(SocialAuthBaseException, ...)`; `django.contrib.messages.error` becomes
`flask.flash`, and `MessageFailure` becomes the `RuntimeError` Flask raises with no session, which
still routes the message into the redirect query string.
`social_flask/context_processors.py` keeps `LazyDict`, `backends()` and `login_redirect()`, reading
`AUTHENTICATION_BACKENDS` from `current_app.config`.
`social_flask/clearsocial.py` (new) replaces the `clearsocial` management command with a
`clearsocial(age_days=14)` function plus a `register_cli(app)` that exposes it as `flask clearsocial`.

**Packaging.** `pyproject.toml` renames the distribution to `social-auth-app-flask`, swaps
`["asgiref>=3.8.1", "Django>=5.2", "social-auth-core>=5.0.0,<6.0.0"]` for
`["Flask>=3.0", "SQLAlchemy>=2.0", "blinker", "social-auth-core>=5.0.0,<6.0.0"]`, replaces the three
`Framework :: Django*` classifiers with `Framework :: Flask`, drops `django-stubs`,
`django-stubs-ext`, `[tool.django-stubs]` and the `mypy_django_plugin` plugin, drops the
`DJ008`/`PT` ruff ignores and the `social_django/migrations` per-file ignore, adds `pytest` to the
dev group and `[tool.pytest.ini_options] testpaths = ["tests"]`, points `[tool.setuptools].packages`
at `social_flask` and adds `[tool.setuptools.package-data]` for `py.typed` and the templates.
`MANIFEST.in` follows the rename and drops `manage.py`. `tox.ini` replaces the four Django
environments with `py{310..314}-flask3` and runs `coverage run -m pytest tests/`. The GitHub
workflows are retargeted and the Django-only `ty.yml` is removed.

**Tests.** The Django `TestCase` suite becomes pytest: a new `tests/conftest.py` builds a per-test
in-memory SQLite engine (`StaticPool`), a `Flask` app with a strict form-data parser and
`keep_trailing_newline`, and calls `init_app`. `tests/settings.py`, `tests/urls.py`,
`tests/test_admin.py` and `tests/test_migrations.py` are deleted; `test_models.py`,
`test_storage_integration.py`, `test_strategy.py`, `test_views.py`, `test_middleware.py` and
`test_context_processors.py` are ported assertion-for-assertion. `tests/TRACEABILITY.md` (new)
records 81 ported tests against the 89 baseline tests and enumerates all nine scope-outs (S1–S9)
with their reasons.

## Files changed

`git diff --stat 4544f6ba..4ec03277`: 71 files, +1790 / −2431.

Added (14): `social_flask/__init__.py`, `clearsocial.py`, `context_processors.py`, `db.py`,
`middleware.py`, `models.py`, `settings.py`, `storage.py`, `strategy.py`, `utils.py`,
`tests/conftest.py`, `tests/TRACEABILITY.md` (plus `social_flask/py.typed` and
`social_flask/views.py` carried over as renames, and
`social_flask/templates/social_flask/partial_pipeline_external_resume.html` as a rename).

Deleted (34): the whole `social_django/` package — `__init__.py`, `admin.py`, `apps.py`,
`config.py`, `context_processors.py`, `fields.py`, `managers.py`, `middleware.py`, `models.py`,
`storage.py`, `strategy.py`, `urls.py`, `utils.py`, `management/**` (3) and `migrations/**` (19) —
plus `manage.py`, `tests/settings.py`, `tests/urls.py`, `tests/test_admin.py` and
`tests/test_migrations.py`.

Modified: `pyproject.toml`, `MANIFEST.in`, `README.md`, `CHANGELOG.md`, `tox.ini`,
`.pre-commit-config.yaml` and the six ported test modules. The upstream migration commit also
edited the GitHub Actions workflows; `.github/` is stripped out of the task image, so the patch
here leaves it alone.

## How verification works

**Hidden suite origin.** The verifier-owned suite in `tests/config.json` `files` is **authored for
this task**, not copied from the reference commit: `tests/conftest.py`,
`tests/test_behaviour_models.py`, `tests/test_behaviour_storage.py`,
`tests/test_behaviour_strategy.py`, `tests/test_behaviour_views.py`,
`tests/test_behaviour_requestglue.py`, `tests/test_hardening_contract.py`,
`tests/test_hardening_models.py`, `tests/test_hardening_storage.py`,
`tests/test_hardening_strategy.py`, `tests/test_hardening_views.py` and
`tests/test_migration_contract.py`, plus an empty
`tests/verifier-requirements.txt` — thirteen entries in all. It covers the same contracts as the reference suite — and more of
them (the `QuerySet` wrapper, `allowed_to_disconnect`, `disconnect_individual`, the `clearsocial`
age window, `Association.store` update-in-place, `get_users_by_email` case-insensitivity) — through
different fixtures, different helper names and different assertions, so restoring the gold test tree
verbatim does not auto-pass anything.

**Totals.** 422 tests in 21 equally weighted groups. A group passes only when every one of its tests
passes, so `test_outputs` = passing groups / 21, and `reward = 0.8 * test_outputs + 0.2 * judge`.

**Runner.** `replace_dirs = ["tests"]` deletes the submission's `tests/` before the hidden tree is
written, and any `conftest.py`, `sitecustomize.py`, `usercustomize.py` or `pytest.ini` the submission
left elsewhere is removed, so the agent cannot influence the suite. `test_paths = ["."]` is
deliberate: pytest derives node ids from the common ancestor of its path arguments, so passing
`tests` would report ids without the `tests/` prefix and no group would ever match. `pytest_ini_extra`
is empty and the generated ini carries `pythonpath = .` (`package_dir`), so `social_flask` is
importable straight from the repository root without an editable install.
`dependency_files = ["tests/verifier-requirements.txt"]` is an intentionally empty, verifier-owned
file: the repository is a **library** that declares its requirements in `pyproject.toml`
`[project].dependencies`, which `pip install -r` cannot consume, so the verifier instead installs its
own pinned target stack from `test_requirements` (`Flask==3.1.3`, `SQLAlchemy==2.0.55`,
`blinker==1.9.0`, `social-auth-core==5.2.0`, `pytest==8.4.2`) out of the offline wheelhouse.
`absent_when`, the `migration_contract_dependencies` group and judge criterion IF-07 are what
actually police the submission's manifests. `python_bin = "/opt/pytest-venv/bin/python"` is the
locked interpreter the image builds, so grading never depends on whatever interpreter the agent left
in `/workspace`.

**Test env.** `TZ=UTC` and `PYTHONDONTWRITEBYTECODE=1`. The suite needs no secrets and never opens a
network socket: every test runs against a fresh in-memory SQLite database created per test by the
verifier's `conftest.py`, and every provider call is mocked at
`social_core.backends.base.BaseAuth.request`.

**Absent rule.** A workspace is "unmigrated" (reward exactly 0.0, judge skipped) when any of the five
`absent_when` rules fires: `pyproject.toml` still declares a `Django` runtime requirement (or is
missing), `social_flask/models.py` or `social_flask/strategy.py` still imports Django (or is
missing), or `social_flask/storage.py` / `social_flask/db.py` was never created. All five fire on the
untouched base commit; none fires on the gold. Surviving `social_django/*.py` modules and a surviving
`manage.py` are policed separately, by the Django-leftover scan in `test_outputs.py`, which zeroes
every group rather than short-circuiting through `absent_when`.

**Expected probes.** Oracle (gold patch applied) = 21/21 groups, 422/422 tests, `test_outputs` 1.0;
nop (untouched base commit) = 0.0 via the absent rule. Both were verified by replaying
`test_outputs.py`'s measurement logic offline against `git archive` checkouts of both commits.
Legacy patterns for the QC oracle lane: `social_django/**`, `social_django/migrations/**`,
`social_django/management/**`, `social_django/templates/**`, `manage.py`, `tests/settings.py`,
`tests/urls.py`.

## Pitfalls an agent is likely to hit

1. **Storage must work with no app context.** `social-core` calls `Storage.user.get_user(...)` and
   friends from places where no Flask app or request is pushed. Flask-SQLAlchemy's `db.session`
   raises there, and so does a `current_app.config` lookup that is not guarded — which is exactly why
   `settings.get_setting` swallows the `RuntimeError` and falls back to the environment.
2. **Naive vs aware datetimes.** SQLite has no timezone-aware column type, so storing
   `datetime.now(timezone.utc)` round-trips to a naive value and later comparisons raise
   `TypeError`. The port normalises to naive UTC in one place (`utcnow`).
3. **`uid` is text.** `get_social_auth` and `create_social_auth` must coerce an integer uid with
   `str()`; the schema stores a `String`. The Django binding did the same, and the case-insensitive
   re-comparison in `AbstractUserSocialAuth.get_social_auth` exists for MySQL collations.
4. **Mutable JSON.** A bare `JSON` column does not notice `extra_data["k"] = v`;
   `MutableDict.as_mutable(JSON)` is needed for `set_extra_data` to persist.
5. **`AuthAlreadyAssociated`, not `IntegrityError`.** `create_user` must catch the SQLAlchemy
   integrity error, roll the session back (otherwise the session stays in a pending-rollback state
   and every later query fails) and re-raise as `AuthAlreadyAssociated`.
6. **`Association.store` is an upsert.** Django used an explicit get-then-create because `issued`
   cannot be null; a blind insert duplicates rows and breaks `oids()` ordering and
   `OpenIdStore.getAssociation`.
7. **`QuerySet` must be lazy and must expose `exists`/`first`/`count`/`delete`/indexing.**
   `social_core.storage.AssociationMixin.oids` calls `cls.get(**kwargs)` and iterates the result;
   returning a list loses `.first()` and returning a `Select` loses iteration.
8. **OpenID needs the real call stack.** `social_core.store.OpenIdStore` reaches
   `AssociationMixin.oids` → `cls.get` → the storage layer; the integration group fails if `get`
   raises `NotImplementedError` or returns the wrong type.
9. **Strategy session outside a request.** `BaseStrategy` calls `session_get`/`session_set` with no
   request bound. `flask.session` raises there, so the strategy must fall back to a per-instance
   dict, and `session_set` must only touch `.modified` when the session has it.
10. **No `ContentType`.** `to_session_value` must identify a model by a dotted class path rather
    than a content-type primary key, and `from_session_value` must resolve it with `module_member`.
11. **Error handler, not middleware.** Flask has no `process_exception`; the equivalent is
    `app.register_error_handler(SocialAuthBaseException, ...)`. Returning a redirect from the handler
    is what turns the failure into a 302; re-raising is what preserves the propagating cases.
12. **`flash` raises `RuntimeError`, not `MessageFailure`.** The fallback that appends
    `?message=...&backend=...` to the error URL must be keyed on that.
13. **Jinja2 drops a trailing newline.** Django's template engine keeps it; template-rendering
    assertions only match once `keep_trailing_newline` is set.
14. **Leaving Django in the manifests.** Removing the imports but leaving `Django>=5.2` (or
    `asgiref`, or the `Framework :: Django` classifiers) in `pyproject.toml` scores 0.0 via the
    absent rule.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | One declarative base and metadata, the Django table set created by `create_all`, naive-UTC timestamps | test group `model_mapping` |
| D2 | `SaveMixin` active-record `save`/`delete`, JSON defaults, association `__str__` | test group `model_active_record` |
| D3 | Association lookups by provider/uid with integer coercion, per-user filtering, user back-reference, no `social_user` shortcut | test group `social_auth_lookups` |
| D4 | `clearsocial(age_days=14)` removing only stale unverified codes and stale partials | test group `stale_data_cleanup` |
| D5 | The `social_core` user-storage classmethods, `AuthAlreadyAssociated` translation, active-users filter, `allowed_to_disconnect` | test group `user_storage_contract` |
| D6 | `Nonce.use`/`get`/`delete` single-use semantics | test group `nonce_storage` |
| D7 | `Association.store` base64 secret and upsert, `get`, `remove`, `oids` ordering | test group `association_storage` |
| D8 | `Code.get_code`, `Partial.load`/`destroy` | test group `code_and_partial_storage` |
| D9 | End-to-end `social_core.store.OpenIdStore` association and nonce workflows | test group `openid_store_integration` |
| D10 | Strategy request surface on Flask/Werkzeug, including the no-request degradation | test group `strategy_request_surface` |
| D11 | Settings lookup with URL coercion and `KeyError`, session methods with and without a request, model session round-trip | test group `strategy_settings_and_session` |
| D12 | Template and string rendering, `html()` response, template strategy, `authenticate` backend path | test group `strategy_templating_and_authentication` |
| D13 | External partial-pipeline resume confirmation form, nonce handshake and every rejection path | test group `partial_pipeline_confirmation` |
| D14 | `social.begin`/`complete`/`disconnect`/`disconnect_individual` with their methods and status codes, plus login and session-expiry helpers | test group `blueprint_routes` |
| D15 | `get_session_timeout` decision table | test group `session_timeout` |
| D16 | `SocialAuthBaseException` handler: flash + redirect, backend-specific error URL and raise settings, debug re-raise, query-string fallback | test group `exception_translation` |
| D17 | `login_redirect` encoding and malformed-body tolerance, lazily evaluated `backends` data, both registered on the app | test group `template_context` |
| D18 | Manifests declare the Flask/SQLAlchemy stack, keep `social-auth-core`, drop Django/asgiref/django-stubs, advertise `Framework :: Flask` and the new package | test group `migration_contract_dependencies` |
| D19 | No Django imports, no `DJANGO_SETTINGS_MODULE`, `social_django/` and `manage.py` gone | test group `migration_contract_django_removed` |
| D20 | Flask 3 / SQLAlchemy 2 in use with the documented package surface: `init_app`, base, scoped session, `QuerySet`, `SaveMixin`, settings helpers, storage mixins, models, strategy, loader helpers, blueprint, error handler, CLI command, shipped template, `py.typed` | test group `migration_contract_target_stack` |
| D21 | Stored schema: Django table names, association columns, `(provider, uid)` uniqueness, configurable column lengths | test group `migration_contract_schema` |
