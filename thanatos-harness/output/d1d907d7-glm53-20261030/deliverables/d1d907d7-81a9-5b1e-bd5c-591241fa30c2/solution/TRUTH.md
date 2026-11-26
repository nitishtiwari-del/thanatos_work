# TRUTH — pythontr_api Django -> Flask (private, not shown to the agent)

## Provenance
- Fork: https://github.com/Zahgon/pythontr_api (parent: https://github.com/huseyinozdemir/pythontr_api)
- Base commit (newest merge-base with the parent): `4e16226de6f99160264aa8f0eadec96983ceacab`
  "Fix git hooks warnings", 2025-04-14.
- Reference commit (fork HEAD, 2 commits ahead): `be844a3f7f58b19e1182798d410854d78dcea682`
  "Harden the migration for benchmark grading", 2026-10-22. This is the graded golden, and it is what
  `task.toml` names as both `reference_commit` and `pull_request`.
- Intermediate commit: `467de806fb27e2b4fbbbd067ba3ba381173f5500`
  "Migrated from Django to Flask", 2026-08-31 — the first migration, superseded by the golden above in
  hardening round 2 (see "Hardening round 2: golden extension"). `task.toml`'s `ahead_commits` lists
  both commits in order. An earlier revision of this file named this commit as the reference; that was
  stale after round 2 and is corrected here.
- `solution/fix.patch` = `git diff --binary --full-index --no-renames base..reference -- . ':(exclude).github'`
  (151 diff entries over 131 files; QC-20 measures 10376 lines changed).
  `.github/` is excluded because `environment/Dockerfile` deletes `/src/.github` when it bakes the
  workspace, so a hunk against that directory can never apply. The only `.github` change in the
  reference is the move of `.github/workflows/prod.yml` to `workflows/prod.yml`, which is a GitHub
  push restriction on the fork, not part of the migration; `workflows/prod.yml` is still added by the
  patch. This exclusion was added to `scripts/analyze_fork.py` in the generator, not to the patch.

## What the reference solution does
The project loses Django and Django REST Framework entirely and is rebuilt on Flask 3.0,
Flask-SQLAlchemy 3.1, Flask-Migrate/Alembic, Flask-Babel, Flask-Login, Flask-Admin and marshmallow.
Because Flask ships none of the batteries the project relied on, the reference rebuilds the parts it
used as project modules:

- `app/__init__.py`: `create_app()` factory (static folder, `LookupConverter` URL converter,
  `merge_slashes = False`, `json.sort_keys = False`, `APIRequest` request class, extension init,
  admin and CLI registration, blueprint mounting, a `before_request` that seeds `g.user`/`g.auth`, and
  an `after_request` that reproduces Django's security headers, `Content-Language`/`Vary`, the
  308 -> 301 downgrade, relative `Location` with an empty body, HEAD without `Content-Length`, the
  admin no-store headers and the exact reason phrases).
- `app/api/`: the DRF-shaped toolkit — `status`, `messages` (the Turkish catalogue, verbatim),
  `exceptions`, `response` (compact JSON, 204 without a content type), `request` (`data`,
  `query_params`, `META`, `COOKIES`, forced authentication), `permissions`, `views` (APIView,
  mixins, view sets, `action`), `routers` (`SimpleRouter`/`DefaultRouter`, `.format` suffix routes,
  API root), `serializers`/`fields`/`validators` on marshmallow, `pagination`, `filters`,
  `authtoken`, and `test` (the `APIClient`/`Client`/`TestCase` the suite drives the app with).
- `core/`: `models/base.py` (Manager/QuerySet/SaveMixin/`unique_slug`), the nine models plus
  `model_token.py` and `model_content_type.py` on the original Django table names, `lookups.py`
  (`field__lookup` translation and `Q`), `aggregates.py` (`Count`/`Avg`/`ExtractHour` and the
  `values().annotate().order_by()[:n]` chain), `hashers.py` (bit-compatible `pbkdf2_sha256`),
  `tokens.py` (Django's `default_token_generator`), `storage.py`, `text.py` (`slugify`), `auth.py`,
  `admin.py` (Flask-Admin views under the `core_<model>` endpoints), `cli.py` (`wait-for-db`),
  `urls.py` (`reverse`), `exceptions.py`, `pagination.py` (`CustomPagination` envelope).
- `app/mail.py` + `app/custom_email_backend.py`: the mail layer (EmailMessage, locmem/console/dummy/
  SMTP backends, `outbox`, `get_connection` with the old dotted paths still resolving, `send_mail`).
- `migrations/`: an Alembic history with one revision per original Django migration, same order,
  seeding the 17 categories and the seven `django_content_type` rows.
- `recipe/`, `user/`, `user/admin/`: serializers, views and URL modules ported onto the new toolkit;
  blueprints replace `urlpatterns`.
- Tooling: `requirements.txt` swaps the stack, `requirements.dev.txt` adds pytest and coverage,
  `pytest.ini`/`conftest.py` replace the Django test runner, `manage.py` becomes a `FlaskGroup`,
  and `Dockerfile`, `docker-compose.yml.example`, `.env_example`, `.travis.yml`, `scripts/`,
  the gunicorn unit and `README.md` are updated. `locale/*/LC_MESSAGES/django.po` is renamed to
  `messages.po` for Flask-Babel.
- Tests: the Django `TestCase` suites are ported to the new client, and the migration adds
  `core/tests/test_aggregates.py`, `test_filters.py`, `test_mail.py`, `test_pagination.py`,
  `test_storage.py`, `test_tokens.py` and `test_wire_contract.py`, which pin the rebuilt internals
  and the Turkish wire strings that previously carried no test at all.

## Files changed
151 diff entries over 131 files; QC-20 measures 10376 lines changed. The largest additions are
`app/api/views.py` (+439), `app/mail.py` (+264),
`app/api/fields.py` (+240), `app/api/routers.py` (+209), `app/api/pagination.py` (+196),
`core/lookups.py` (+195), `core/tests/test_mail.py` (+462), `app/settings.py` (rewritten),
`core/admin.py` (rewritten) and the ten Alembic revisions under `migrations/versions/`. The ten
Django migrations in `core/migrations/`, `core/management/`, `core/apps.py`, `recipe/apps.py` and
`user/apps.py` are deleted, and `scripts/run-django-tests.sh` becomes `scripts/run-flask-tests.sh`.

## Verification
- Hidden tests = the reference commit's full suite (214 tests in `core/tests`, `recipe/tests`,
  `user/tests`, plus the shared root `conftest.py`), a generated
  `core/tests/test_migration_contract.py` (9 tests) and a generated
  `user/tests/test_page_visit_api.py` (7 tests) = 230 tests in 28 groups, plus 27 hardening-round-1
  tests in 6 groups (see below) = **257 tests in 34 groups**. They replace the
  workspace's `core/tests`, `recipe/tests` and `user/tests` directories before the run, and any other
  `conftest.py` the submission ships is deleted.
- `test_page_visit_api.py` was added after QC-D9 showed that a mutant of
  `user/admin/views/view_page_visit.py` (reverting `request.get_data()` back to Django's
  `request.body`) survived with full reward: the page-visit tracking and reporting actions carried no
  test at all. The seven tests drive `track_page_visit`, the bot filter, the article read counter,
  `visitor_statistics`, `referrer_analysis` and the staff-only collection, and they kill that mutant.
- Two endpoints of that view set are left untested on purpose because they are broken in the
  reference exactly as they were in the Django original: `GET /api/user/admin/page-visits/` raises
  `ImproperlyConfigured` (the serializer declares `session_id` and `extra_data`, which are not
  `PageVisit` columns) and `content_performance` raises `FieldError` (it averages `time_spent`, which
  the model has never had). The instruction therefore only claims their routes exist.
- `user/admin/tests/test_user_admin_api.py` is deliberately **not** graded: the reference's own
  `pytest.ini` does not collect it (`user/admin/tests` is not a package and the Django runner never
  found it either), and three of its five tests fail on the reference commit. Grading it would make
  the reference fail its own tests.
- The verifier runs pytest with its own ini, so the submission's `pytest.ini` is ignored; the ini
  carries `python_files`, `python_classes = *Tests` and `python_functions = _no_bare_functions_`,
  which is what keeps the module-level `test_user` / `test_category` fixture helpers from being
  collected as tests. Every real test is a `unittest.TestCase`, which pytest collects regardless of
  those two patterns.
- Test env: `FLASK_TESTING=true` plus the `DB_*`, `EMAIL_*`, `ALLOW_HOST`, `SITE_URL`, `DEBUG` and
  `RECAPTCHA_*` variables listed in `tests/config.json`. The values match what the hidden
  `conftest.py` would otherwise default them to; nothing connects to a server (the suite migrates a
  throwaway SQLite file per test).
- Absent migration -> reward 0 without running the judge. Five rules name the obvious files
  (`requirements.txt` still lists a Django package, or `app/settings.py`, `app/urls.py`, `manage.py`
  or `core/models/model_user.py` still imports Django) and two `glob_present` rules sweep the whole
  repository: any `requirements*.txt` listing a Django package, and any `*.py` importing `django` or
  `rest_framework`. The repository-wide pair was added after QC-D7 showed the path-based rules were
  blind to the old tree surviving under a different path: `blindness-vendor` (the gold plus the whole
  original tree copied into `vendored_original/`) scored 1.0 and `partial-revert` (the gold plus the
  25 files the migration deleted, restored at their original paths) scored 0.963. Both now score 0.
  The rule implementation in `templates/common/test.sh` and `templates/python/test_outputs.py` was
  given a vendored-directory skip list (`.venv`, `venv`, `site-packages`, ...) in the same change, so
  an agent venv left inside `/workspace` cannot trip a repository-wide rule with the packages it
  installed; a copy of the old tree under any other path still does.
- Expected: oracle 1.0 on the tests part (judge disabled locally), nop 0.0.
- Judge: the 26 generic criteria minus **IF-06** plus TS-01..TS-04. IF-06 ("no compatibility shim for
  the old stack") is dropped because this migration's whole point is to keep the DRF-shaped call sites
  (`Model.objects.filter`, `app.api.status`, `viewsets.ModelViewSet`, `reverse('recipe:article-list')`)
  working on Flask; the instruction requires exactly what IF-06 penalises, so keeping it would punish
  a compliant solution.

## Pitfalls for agents
- The surface area is the hard part: the suite imports `app.api.{status,messages,exceptions,filters,
  pagination,test}`, `app.mail`, `app.custom_email_backend`, `core.{models,lookups,aggregates,storage,
  tokens,cli,urls,pagination,exceptions}` and `recipe.serializers`. Missing any one module fails a
  whole group.
- The suite builds the app itself: `create_app()` must work with `FLASK_TESTING=true`,
  `SERVER_NAME='testserver'` and a pushed application context, and `flask_migrate.upgrade()` must
  migrate whatever engine is assigned to `db.engines[None]`. A model that caches its own engine or
  session breaks every test.
- The API test modules call `reverse('recipe:article-list')` at import time, so the router must
  publish those endpoint names and `core.urls.reverse` must accept the colon spelling.
- `Category.query.count()` is 17 straight after migrating: the category migration seeds rows, and
  several tests count against that baseline (`test_categories_limited_to_user` expects 19,
  `PaginatorTests` expects 17/4 pages, `SearchFilterTests` expects the seeded `Programlama` rows).
- `create_user` leaves `is_active` false, so `force_authenticate` has to bypass the authenticators
  rather than mint a token; a token-based shortcut would 401.
- `unique_slug` does not exclude the row being saved, so saving twice drifts the slug to `name-1`.
  That is deliberate and observable.
- `Message.objects` must filter `is_delete` inside the manager, not at the call sites.
- `ExtractHour` has to cast `strftime('%H', ...)` to an integer on SQLite so the JSON matches
  PostgreSQL.
- `CookieTokenAuthentication` must stay dead: the built-in user table was swapped out, the manager
  access raises `AttributeError` and the authenticator swallows it. Making the cookie work changes
  who can reach protected endpoints.
- `wait_for_db` must look the connection up through `ConnectionHandler.__getitem__` once per attempt
  and skip the probe under `TESTING`; the command test patches that method and counts the calls.

## Grader correction, 2026-10-20 (absent-migration gate)

The absent rule for `app/urls.py` had `missing_is_absent: true`, so a delivery that deletes `app/urls.py` was scored as "migration absent" (reward 0, judge skipped). The instruction never requires `app/urls.py`, and no hidden test imports it. A Flask migration may legitimately drop Django's URL configuration, as a real Opus 5 delivery did (it deleted the file and left no Django anywhere).

The rule is now `missing_is_absent: false`:
- a present `app/urls.py` that still imports Django is still absent;
- the repo-wide `glob_present` rules still catch any Django/DRF import or requirement anywhere;
- an untouched repository (nop) still scores 0.

Nothing else in the grader changed.

## Judge mode, 2026-10-20 (individual instead of batched)

With 29 criteria, the batched judge sends one structured-output schema covering all of them, and Anthropic rejects it ("The compiled grammar is too large, which would cause performance issues"). The verifier then wrote no reward file at all (observed on a real Opus 5 run, 2026-10-20 07:54). RewardKit's `mode = "individual"` asks the same 29 binary criteria one call each, with the same weights and the same weighted mean. The criteria, the reward formula and the grading are unchanged; only the transport of the judge calls differs.

Both corrections now live in the generator inputs, so a re-scaffold keeps them: `spec.json` carries `missing_is_absent: false` on the `app/urls.py` rule and `judge.mode = "individual"` (the installed `scaffold_task.py` gained an optional `judge.mode` key, default `batched`, documented in `references/spec.md`).

## Hardening round 1, 2026-10-20

Why: a real Opus 5 run (79 min, finished normally) was regraded at reward 0.9005 (tests 25/28, judge 0.931), above the 0.80 target. The instruction (~4.7k words) states many behaviours no hidden test checked. Six groups were added, every expectation taken from the instruction and from what the Django version answered for the same request (checked against the base commit running on Django 4.2.30 / DRF 3.15.2 in a scratch venv). All 28 existing groups and 230 tests are unchanged; the new groups are independent and equally weighted.

| group | tests | file | what it checks (instruction excerpt it is aligned to) |
|---|---|---|---|
| `database_schema` | 4 | `core/tests/test_schema_contract.py` | every Django table and column exists after `upgrade()` (column sets taken from Django's own `migrate` on the base commit); the 17 seeded categories with name, title, title_h1, short_name, slug and parent; exactly ten linear Alembic revisions, and applying them one at a time introduces the tables in the original migration order (`core_user`, `core_category`, `core_article`+`core_article_categories`, `core_comment`, `core_message`, -, `core_slider`, `core_user.github`, `core_pagevisit`, `core_activationcode`) — "Replace the ten Django migrations ...", "The schema must keep the Django table and column names ...", "The migrations must seed the same rows they seed today ..." |
| `router_contract` | 5 | `core/tests/test_router_contract.py` | `GET /api/recipe/` and `GET /api/user/admin/` answer the API root document (keys and collection paths); `/categories.json` and `/articles/<id>.json` answer like their slash forms; anonymous DELETE/PUT/PATCH on a collection answer 401 before an authenticated DELETE answers 405 — "`app/api/routers.py` must provide `SimpleRouter` and `DefaultRouter` ...", "`GET /api/recipe/` and `GET /api/user/admin/` must keep answering `200` with the API root document" |
| `validation_messages` | 9 | `core/tests/test_validation_messages.py` | required / blank / null, invalid e-mail, min and max length, taken unique e-mail and username (`Bu email alanına sahip user zaten mevcut.`), related pk that does not exist / has the wrong type, invalid integer, non-staff approval — each the exact Turkish string Django answered — "Field-level validation errors must keep the Turkish wording Django and Django REST Framework ..." |
| `response_headers` | 4 | `core/tests/test_response_details.py::ResponseHeaderTests` | `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`, `Cross-Origin-Opener-Policy: same-origin`, `X-Frame-Options: DENY`, negotiated `Content-Language` (`tr`, `en` on request), `Vary` including `Accept-Language` on 200/401/404 answers; `Allow` on five API endpoints and on the token endpoint — "API answers, error answers included, and not-found pages must keep the headers ...", "Every API answer must keep its `Allow` header ..." |
| `trailing_slash_redirect` | 3 | `core/tests/test_response_details.py::TrailingSlashTests` | collection, detail and query-string URLs without the slash answer 301, bare-path `Location`, empty body — "A URL that lacks only its trailing slash must keep answering `301` ..." |
| `timestamp_format` | 2 | `core/tests/test_response_details.py::TimestampTests` | `created_at` / `updated_at` render as UTC ISO 8601 with a trailing `Z` and match the stored value — "Date-time fields must keep rendering as UTC ISO 8601 strings with a trailing `Z` ..." |

Instruction changes made with this round (no requirement was added that the Django version did not already exhibit, and none reveals the implementation):
- typo fix: the schema bullet listed `core_page_visit`; Django's table (and the reference's) is `core_pagevisit`. The Opus delivery followed the typo, so its `database_schema` failure is caused by the old wording and should not be counted as a model error for that run.
- `validation_messages`: one bullet stating that field-level validation errors keep Django/DRF's Turkish wording (the existing `messages.py` bullet already required "the field-level validation strings" verbatim).
- `router_contract`: one bullet naming the two API root documents (the routers bullet already required `DefaultRouter` to publish one).
- `response_headers`, `trailing_slash_redirect`, `timestamp_format`: one bullet each for behaviour implied by "keeping every observable behaviour the clients of this service see today", which the reference already implemented (see `app/__init__.py` `after_request` and the date-time field).
- scoring: 28 -> 34 groups.

Results: reference (`fix.patch` on the base commit) 257/257 passed, twice, locally; Opus 5's real delivery (run pass1-r2) fails all six new groups locally (admin API root raises `BuildError`; `Bu alan benzersiz olmalıdır.` / wrong pk-type message; no middleware or `Allow` headers; 308 with an absolute `Location`; timestamps without `Z`; `core_page_visit`). Candidate groups that Opus passed (ORM manager/lookups/Q, content types, slugify, hashers/authenticate, token model, JSON rendering, request parsing, `reverse`, token-header grammar, cookie auth, configuration keys, entry points, toolkit classes) were written and checked on the reference but not added, to keep this round to behaviour that discriminates.

Observation, not changed: the content-type bullet says the seeded `django_content_type` rows are user, category, comment, article, ... "in that order"; the reference reproduces Django's real numbering (15 rows, `core.article` before `core.comment`). No test pins either order.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | The custom user model, its manager entry points and its password handling behave as before | test group `resources_and_endpoints` |
| D2 | Category creation and its unique name and short-name constraints are preserved | test group `resources_and_endpoints` |
| D3 | Article creation, its unique title and its category relation behave as before | test group `resources_and_endpoints` |
| D4 | Comments keep their generic relation to articles and to other comments | test group `resources_and_endpoints` |
| D5 | Slider creation and its unique title constraint are preserved | test group `resources_and_endpoints` |
| D6 | Private messages keep the soft-delete manager, the Q lookups and the ordering the project reads them with | test group `resources_and_endpoints` |
| D7 | The reporting aggregates build the same column expressions and reject unknown fields | test group `query_and_reporting` |
| D8 | The values/annotate/order_by/slice query chain the reports are written against still produces the same rows | test group `query_and_reporting` |
| D9 | The free-text search filter backend keeps its term parsing and its matching rules | test group `filtering` |
| D10 | The exact-match filter backend keeps its boolean parsing and its field discovery | test group `filtering` |
| D11 | Page counting, page slicing, page links and query-parameter rewriting are preserved | test group `pagination` |
| D12 | The paginated response envelope keeps its keys, their order and its link values | test group `pagination` |
| D13 | Uploaded-file storage keeps its names, its collision suffixes and its move and delete semantics | test group `platform_routing_and_storage` |
| D14 | Password-reset token encoding, generation, validation and expiry are unchanged | test group `auth_and_identity` |
| D15 | Outgoing message building and the in-memory, console and dummy mail backends behave as before | test group `mail` |
| D16 | The SMTP mail backend and its relaxed-TLS subclass keep their connection and failure handling | test group `mail` |
| D17 | Backend resolution from configuration paths and the send helper behave as before | test group `mail` |
| D18 | The administration site pages and the wait-for-database command still work | test group `platform_routing_and_storage` |
| D19 | Unauthenticated, unauthorized, unsupported-method and unsupported-media-type responses keep their status codes and Turkish bodies | test group `http_contract_and_negotiation` |
| D20 | The Authorization: Token header grammar, inactive-user rejection and client credential handling are preserved | test group `auth_and_identity` |
| D21 | The category collection keeps its public read, its serialized payload, its ordering and its staff-only create | test group `resources_and_endpoints` |
| D22 | The article endpoints keep their status codes, their not-found behaviour and the me filter | test group `resources_and_endpoints` |
| D23 | The comment endpoints keep their public create and the article and comment update paths | test group `resources_and_endpoints` |
| D24 | The private-message endpoints keep their authentication, their inbox and outbox filters and their method rules | test group `resources_and_endpoints` |
| D25 | The slider endpoints keep their status codes, their not-found behaviour and the me filter | test group `resources_and_endpoints` |
| D26 | Registration, token issuing and the profile endpoint keep their payloads and status codes | test group `resources_and_endpoints` |
| D27 | Page-visit tracking, bot filtering, read counting and the visitor and referrer reports behave as before | test group `resources_and_endpoints` |
| D28 | The project runs on the Flask target stack with the Django stack, scaffolding and migrations gone | test group `platform_routing_and_storage` |
| D29 | The Alembic history keeps the Django tables and columns, one revision per original migration in order, and the seeded categories | test group `platform_routing_and_storage` |
| D30 | Both API root documents, the format-suffix routes and the 401-before-405 rule of the routers are preserved | test group `platform_routing_and_storage` |
| D31 | Field-level validation errors keep the Turkish wording Django and Django REST Framework produced | test group `message_wording_both_languages` |
| D32 | API answers keep the security, locale and Allow headers the Django stack stamped on them | test group `platform_routing_and_storage` |
| D33 | A URL missing only its trailing slash keeps answering 301 with a bare-path Location and an empty body | test group `platform_routing_and_storage` |
| D34 | Date-time fields keep rendering as UTC ISO 8601 with a trailing Z | test group `platform_routing_and_storage` |
| D35 | Core/lookups.py keyword lookups: exact, iexact, contains, icontains, in (values and instances), range, gt/gte/lt/lte, isnull, starts/endswith and their i-variants, and __ traversal through foreign keys and many-to-many | test group `query_and_reporting` |
| D36 | Q objects combined with / and &, nested, mixed with keyword lookups, across relations, and resolved lazily against the model that applies them | test group `query_and_reporting` |
| D37 | Manager querysets: chained filter(), order_by() with field names and - prefix, FieldError on an unknown field, count(), boolean exists(), last(), indexing, slicing and delegation to the SQLAlchemy query | test group `query_and_reporting` |
| D38 | Values()/annotate() row dicts: value columns before annotated ones whatever the call order, repeated values() keeping call order, annotations in declaration order, annotate() without values() as one row | test group `query_and_reporting` |
| D39 | SearchFilter: every whitespace/comma separated term must match case-insensitively as a substring of at least one search field; null bytes stripped; blank search untouched | test group `filtering` |
| D40 | SearchFilter and FieldFilterBackend applied to one queryset in either order: absent parameters skipped, boolean and raw comparisons anded, unparsable boolean empties the result, undeclared views untouched | test group `filtering` |
| D41 | Replace_query_param/remove_query_param re-encoding the remaining parameters sorted by key, repeated parameters, encoded values, fragments, and next/previous links keeping the other parameters | test group `pagination` |
| D42 | Page boundaries: past-the-end pages raising NotFound with the Turkish invalid-page detail, page=last on exact and short last pages, InvalidPage for non-numbers and numbers below one, the empty first page | test group `pagination` |
| D43 | Turkish field-level wording on the comment and message endpoints: required, blank and null in form and JSON bodies, each field's own maximum length, several fields failing together, nothing created on failure | test group `message_wording_both_languages` |
| D44 | Turkish wording for related primary keys that do not exist or have the wrong type (single and many), a missing many-related field, a taken article title, an invalid integer | test group `message_wording_both_languages` |
| D45 | APIException envelope: get_body() {detail}, overrides, auth_header as WWW-Authenticate, every error class with its status and Turkish detail, ValidationError whose body is the field mapping, both shapes over HTTP | test group `http_contract_and_negotiation` |
| D46 | The installed request class's data property: JSON (with charset), url-encoded and multipart form plus files, an empty multi-dict for a zero-length body of any type, ParseError on malformed JSON, UnsupportedMediaType otherwise; query_params and META | test group `http_contract_and_negotiation` |
| D47 | EmailMessage headers: one Subject/From/To/Date/Message-ID each, recipients in one To header, RFC 2822 Date, unique bracketed Message-ID, extra_headers adding headers but never overriding To in any spelling | test group `mail` |
| D48 | A UTF-8 text/plain body, Turkish bodies and subjects round-tripping, MIME-encoded subjects surviving folding, seven-bit headers on the wire | test group `mail` |
| D49 | Core/text.py slugify matching Django's vectors with and without allow_unicode, Turkish titles, and Content-Language/Vary negotiated from Accept-Language (tr unless en is preferred) | test group `platform_routing_and_storage` |
| D50 | App/api/permissions.py: SAFE_METHODS, BasePermission defaults, AllowAny, IsAuthenticated, IsAdminUser, IsAuthenticatedOrReadOnly across safe and unsafe methods | test group `auth_and_identity` |
| D51 | Core/auth.py authenticate(): positional and keyword calls, wrong password, missing credentials, an inactive user refused with the right password, an unknown email still running a password hash | test group `auth_and_identity` |
| D52 | Core/hashers.py: verifying pbkdf2_sha256 strings the Django deployment stored, iterations read from the string, byte-identical encode, make_password/salt/get_random_string/is_password_usable/check_password | test group `auth_and_identity` |
| D53 | A duplicate unique column raising IntegrityError leaves no partial row, the original untouched and the session usable, and a refused signup does not break the next request | test group `resources_and_endpoints` |
| D54 | TokenAuthentication's Turkish invalid-header details for a keyword without credentials and for credentials with spaces, an unknown key, a valid key, and other schemes falling through to not-authenticated | test group `auth_and_identity` |
| D55 | App/api/messages.py holding, verbatim, the Turkish strings the instruction lists, the invalid-token-header strings, the field-level strings and the cookie, article-serializer and ownership strings | test group `message_wording_both_languages` |
| D56 | Compact JSON with ,/: separators and non-ASCII left as UTF-8 on the wire, and the Response(data, status, headers, content_type) signature | test group `http_contract_and_negotiation` |
| D57 | App/api/status.py constants and the is_informational/is_success/is_redirect/is_client_error/is_server_error helpers on their class boundaries | test group `http_contract_and_negotiation` |
| D58 | APIClient: get payload as query string, the response wrapper exposing status_code/headers/content/data and delegating to the Flask response, credentials persisting with the call's headers winning, force_authenticate signing in an inactive user and None signing out, TestCase.assertContains | test group `platform_routing_and_storage` |
| D59 | Core/urls.py reverse(): colon and dotted spellings agreeing, positional arguments filling the rule, every route name the project addresses itself by resolving | test group `platform_routing_and_storage` |
| D60 | AnonymousUser truthy with falsy attributes, g.user/g.auth/g.successful_authenticator set for every request, and a session cookie never authenticating | test group `auth_and_identity` |
| D61 | Turkish field-level wording on the category serializer: every required field, each field's own maximum length, blank values, a taken name, a parent category that does not exist | test group `message_wording_both_languages` |
| D62 | Turkish field-level wording on the article serializer: title limits, required titles, categories of the wrong type, one missing category among several | test group `message_wording_both_languages` |
| D63 | Turkish field-level wording on the slider serializer: required title, title limit in JSON, a taken title | test group `message_wording_both_languages` |
| D64 | Turkish field-level wording on the profile PATCH: name and surname limits, an invalid email, a taken username | test group `message_wording_both_languages` |
| D65 | Authentication and permission details in the negotiated language: not authenticated, token-header errors, unknown token, inactive user, permission denied, the staff-only collection | test group `message_wording_both_languages` |
| D66 | 405, 415, invalid-page and default exception details in the negotiated language, and the malformed-JSON detail carrying the parser message in both languages | test group `message_wording_both_languages` |
| D67 | Field-level errors on sign-up, token, comment, article, category, slider and profile in English for an English client, with null and blank distinct in English | test group `message_wording_both_languages` |
| D68 | Taken unique values reported as '<model> with this <field> already exists.' for an English client on sign-up, category and profile | test group `message_wording_both_languages` |
| D69 | Strings the previous catalogue never translated read the same in both languages, a non-object body is reported under non_field_errors, and the project's own strings stay as written | test group `message_wording_both_languages` |
| D70 | Which language the messages use: Turkish without a header, for an unsupported language and when preferred, English for a weighted or regional English preference, Turkish outside a request, through the suite's client too | test group `message_wording_both_languages` |
| D71 | Renderer selection from Accept: 406 with the Turkish detail for media types nothing renders and for an empty header, wildcards, lists, quality values and client parameters accepted, Vary naming Accept and Accept-Language | test group `http_contract_and_negotiation` |
| D72 | ?format= and the .<format> suffix: json selects the JSON renderer, an unknown format is 404 in the negotiated language, and the chosen format must still satisfy Accept | test group `http_contract_and_negotiation` |
| D73 | Negotiation answers before authentication, the method check, validation and the object lookup, on the API root too, in the negotiated language | test group `http_contract_and_negotiation` |
| D74 | An indent media-type parameter pretty-prints success and error bodies with ',' / ': ' separators, clamped to 8, while 0 or an unparsable value stays compact | test group `http_contract_and_negotiation` |
| D75 | The OPTIONS document of each collection, detail, user endpoint and the API root: name, description, renders and the parses list in each view's parser order, signed in and anonymously | test group `http_contract_and_negotiation` |
| D76 | The OPTIONS actions map: POST on collections and PUT on details, every serializer field's type, required, read_only, label, length limits and nested child description, with labels in the negotiated language | test group `http_contract_and_negotiation` |
| D77 | Which writes OPTIONS describes: none for a missing object or the root, the form for anonymous writers where writing is open, and the refusal itself where the caller may not read the view | test group `http_contract_and_negotiation` |
| D78 | The 15 django_content_type rows with the deployed numbering, get_for_model/get_for_id resolving them, and comment payloads carrying 10 for an article and 11 for a comment | test group `platform_routing_and_storage` |
| D79 | Outside the testing configuration view-set lists answer the CustomPagination envelope, a single page has no links, details are not paginated, and the testing configuration keeps plain lists | test group `pagination` |
| D80 | 27 rows a page outside testing: next/last links on the first page, previous/first links on the second, page=last, and a page past the end answering 404 in the negotiated language | test group `pagination` |

## Hardening round 2: golden extension

`fix.patch` now also carries behaviour the Django service showed that the first golden lacked.
It was verified against the original service running locally:

- **Negotiated language.** `app/api/messages.py` holds each translated string as a `Message`
  (Turkish value, `.en` attribute). `localize()` picks the request's negotiated language and runs
  before formatting, in exceptions, fields, validators and serializers. An invalid boolean reads
  `Must be a valid boolean.`; a non-object body is reported under `non_field_errors`.
- **Content negotiation.** `app/api/negotiation.py`, applied in `APIView.dispatch` before
  authentication: `?format=` and the `.<format>` suffix, `Accept` matching, `406 NotAcceptable`,
  the `indent` parameter, and `Vary: Accept, Accept-Language` merged into one header.
- **OPTIONS metadata.** `app/api/metadata.py` builds the `actions` map from the serializer
  fields (`metadata_type`, labels, length limits, nested children), with per-view
  `parser_media_types` and the router root description.

Hidden tests for this round:

- `test_query_semantics.py`
- `test_filter_composition.py`
- `test_pagination_edges.py`
- `test_error_envelope.py`
- `test_mail_i18n.py`
- `test_auth_permissions.py`
- `test_transactions.py`
- `test_contract_edges.py`
- `test_http_contract.py`
- `test_resource_validation.py`
- `test_language_negotiation.py`
- `test_content_negotiation.py`
- `test_options_metadata.py`
- `test_content_types.py`
- `test_production_pagination.py`

Total: 80 groups, 563 tests.
