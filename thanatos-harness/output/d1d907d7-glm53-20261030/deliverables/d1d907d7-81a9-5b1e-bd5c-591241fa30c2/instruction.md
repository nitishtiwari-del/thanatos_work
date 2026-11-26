# Migrate pythontr_api from Django to Flask

Migrate `/workspace` (the pythontr.com backend) from **Django 4.2 + Django REST Framework** to **Flask 3.0** on
**Flask-SQLAlchemy / Alembic**, preserving the behaviour below.

## Project and interfaces

**Dependencies.** `requirements.txt` adds exactly `Flask>=3.0.0,<3.1.0`, `Flask-SQLAlchemy>=3.1.1,<3.2.0`,
`Flask-Migrate>=4.0.7,<4.1.0`, `Flask-Babel>=4.0.0,<4.1.0`, `Flask-Cors>=4.0.1,<4.1.0`,
`Flask-Login>=0.6.3,<0.7.0`, `Flask-Admin>=1.6.1,<1.7.0`, `marshmallow>=3.21.0,<3.22.0`,
`SQLAlchemy>=2.0.30,<2.1.0`, `alembic>=1.13.0,<1.14.0`, `Werkzeug>=3.0.0,<3.1.0`, `WTForms>=3.0.1,<3.1.0`,
`itsdangerous>=2.1.2,<2.3.0` and `asgiref>=3.7.0,<3.9.0`; keeps `psycopg2-binary>=2.9.5,<3.0.0`,
`Pillow>=11.0.0,<11.1.0`, `python-dotenv>=1.0.0,<1.1.0`, `requests>=2.32.0,<2.33.0`,
`gunicorn>=22.0.0,<22.1.0` and `user-agents>=2.2.0,<2.3.0`; and removes `Django`, `djangorestframework`,
`django-cors-headers`, `django-filter` and `django_simple_captcha`. `requirements.dev.txt` adds
`pytest>=7.4.4,<8.0.0`, and a `pytest.ini` exists. Dependencies come from the offline wheelhouse at
`/opt/wheelhouse` (`PIP_NO_INDEX=1`); verification has no external network access.

**Old stack removed.** No Python module may import `django` or `rest_framework` and no `requirements*.txt` may
list a Django package. Delete `core/migrations/`, `core/management/`, `core/apps.py`, `recipe/apps.py` and
`user/apps.py`; rename `locale/<lang>/LC_MESSAGES/django.po` to `messages.po` for `en` and `tr`. `manage.py`
becomes a `flask.cli.FlaskGroup`. Update `Dockerfile`, `docker-compose.yml.example`, `.env_example`,
`.travis.yml` and `scripts/` to run the new stack.

**Application and configuration.** `app/__init__.py` exposes `create_app(config=None)` returning a `flask.Flask`;
`app/extensions.py` exposes `db` (a `flask_sqlalchemy.SQLAlchemy` on a `sqlalchemy.orm.DeclarativeBase` subclass)
and `migrate`. `app/settings.py` reads the same environment variables (`ALLOW_HOST`, `DEBUG`, `DB_*`, `EMAIL_*`,
`DEFAULT_FROM_EMAIL`) and translates Django `DB_ENGINE` paths (for example `django.db.backends.postgresql`) to the
SQLAlchemy dialect. Config keys include `BASE_DIR` (project directory as a string), `PAGE_SIZE` (27), `SITE_URL`,
`MAIL_BACKEND`, `MAIL_SERVER`, `MAIL_PORT` and `MAIL_USERNAME`. `FLASK_TESTING=true` selects, at import time, the
testing configuration (`TESTING` true, in-memory SQLite).

**Verifier contract.** Grading replaces `core/tests/`, `recipe/tests/` and `user/tests/` and writes its own root
`conftest.py`, which runs `*Tests` classes with `FLASK_TESTING=true`, `DB_ENGINE=sqlite` and
`EMAIL_BACKEND=locmem`. It calls `create_app()` once, sets `testing = True` and
`config['SERVER_NAME'] = 'testserver'`, leaves `app_context().push()` in place, points `db.engines[None]` at a
SQLite engine and calls `flask_migrate.upgrade()` — so `migrate` uses `directory` set to the repository's
`migrations/` and the Alembic env takes its engine from the extension. Each test reassigns `db.engines[None]` to
its own database copy and calls `db.session.remove()`, so no model may cache an engine, connection or session. The
conftest builds `Client(app)` and `APIClient(app)` from `app.api.test`.

Interface names (more under Behavior):

```text
core.models          Article, Category, Comment, ContentType, Message, PageVisit, Slider, Token, User,
                     get_user_model(); core.models.model_user.avatar_image_file_path,
                     core.models.model_article.article_image_file_path
core.hashers         make_password, check_password, encode, salt, is_password_usable, get_random_string
core.text            slugify(value, allow_unicode=False)
core.auth            authenticate(request=None, username=None, password=None, **kwargs)
core.urls            reverse(viewname, args=None, kwargs=None, **extra)
app.api.status       the HTTP_<code>_<NAME> constants for every status named below, plus
                     is_informational, is_success, is_redirect, is_client_error, is_server_error
app.api.response     Response(data=None, status=200, headers=None, content_type=None)
app.api.request      the request_class
app.api.permissions  SAFE_METHODS, BasePermission, AllowAny, IsAuthenticated, IsAdminUser,
                     IsAuthenticatedOrReadOnly
app.authentication   AnonymousUser, TokenAuthentication, CookieTokenAuthentication
recipe.serializers   CategorySerializer
```

Route names stay `recipe:category-list`, `recipe:category-detail`, `recipe:article-list`,
`recipe:article-detail`, `recipe:comment-list`, `recipe:comment-detail`, `recipe:message-list`,
`recipe:message-detail`, `recipe:slider-list`, `recipe:slider-detail`, `user:create`, `user:token`, `user:me`,
`user:admin:users-list`, `user:admin:users-detail`, `user:admin:page-visits-list`,
`user:admin:page-visits-detail`, `user:admin:page-visits-track-page-visit`,
`user:admin:page-visits-visitor-statistics` and `user:admin:page-visits-referrer-analysis`.

## Behavior

**Query layer and reporting.** Every `objects` has `create(**fields)` (through `save()`), `filter(*args,
**lookups)`, `get(**lookups)` and `all()`. Querysets support `filter()`, `order_by()` with names and `-` for
descending, `count()`, `exists()`, `last()`, iteration and indexing, delegating the rest to the SQLAlchemy query.
Instances have `save()` (commits, returns itself), `delete()`, `refresh_from_db()`, a `get(pk)` class method and
`pk`. `core.lookups` translates `field`, `field__exact`, `iexact`, `contains`, `icontains`, `in` (values or
instances), `range`, `gt`, `gte`, `lt`, `lte`, `isnull`, `startswith`, `istartswith`, `endswith` and `iendswith`,
traverses `__` through foreign keys and many-to-many, and ANDs several lookups; `column(model, name)` resolves a
column; `Q` is a lazy lookup bag combinable with `|` and `&`, nestable, mixable with keyword lookups and resolved
against the applying queryset's model. `core.exceptions.FieldError` (an unknown field in a query or aggregate)
surfaces as a server error. `core.aggregates` `Count(field, distinct=False)`, `Avg(field)` and `ExtractHour(field)`
have `expression(model)` giving `count`, `count(distinct ...)`, `avg` or the integer hour of a timestamp on SQLite
and PostgreSQL, raising `FieldError` for an unknown field. `queryset(query, model)` chains `values(*fields)`
(groups by them, accumulating across calls), `annotate(**aggregates)` (non-aggregates become groupable values) and
`order_by(*fields)` with `-`; `count()` counts the underlying rows; iteration yields dicts with value columns, in
`values()` order, before annotated ones, in declaration order, whichever came first; `annotate()` alone yields one
dict over all rows; `values()` without an aggregate yields the grouped value columns only; slicing and indexing
limit and offset.

**Filtering.** `app.api.filters.BaseFilterBackend.filter_queryset(request, queryset, view)` raises
`NotImplementedError`; `_is_boolean(column)` reports a boolean column. `SearchFilter` reads `?search=` via
`get_search_terms(request)` (strips null bytes, splits on whitespace and commas) and `search_fields` via
`get_search_fields(view)` (`None` when undeclared); each term must match some field case-insensitively as a
substring, and no parameter or no fields leaves the queryset untouched. `FieldFilterBackend` reads
`filterset_fields` via `get_filterset_fields(view)` (empty when undeclared), skips absent parameters, matches
booleans against `true`/`false`/`1`/`0`, returns no rows for an unparsable boolean and compares others to the raw
value. Both take the model from the view's `model`, accept a plain SQLAlchemy query or a manager queryset, and
compose in either order.

**Pagination.** `app.api.pagination.replace_query_param(url, key, val)` and `remove_query_param(url, key)` rewrite
one parameter and re-encode the rest sorted by key, keeping repeats in order, collapsing a repeated target,
URL-encoding values and keeping the fragment. `Paginator(object_list, per_page)` has `count` (zero-argument
`count()` else `len()`), `num_pages` at least 1, `validate_number()` raising `InvalidPage` for a non-number, below
1 or past the end, and `page(number)` with `len()`, iteration, indexing, `has_next()`, `has_previous()`,
`next_page_number()` and `previous_page_number()`. `PageNumberPagination` (a `BasePagination`) reads `PAGE_SIZE`
and `page`, treats `page=last` as final, raises `NotFound` past the end with the invalid-page detail, and builds
`next`/`previous` from the request URL, dropping `page` for the first page. `core.pagination.CustomPagination`
emits exactly `count`, `first_page`, `last_page`, `next`, `previous`, `last_page_number`, `current_page`,
`results` in that order, with site-relative links, `first_page` the previous link without `page` and `last_page`
the next link with `page` set to the last number. Outside testing every view-set list uses `CustomPagination` with
`PAGE_SIZE` 27; under testing lists are plain arrays, read from `TESTING` per request. Details are never
paginated; past the end answers `404` with the invalid-page detail in the negotiated language.

**Mail.** `app.mail.EmailMessage(subject='', body='', from_email=None, to=None, connection=None)` has
`recipients()`, an `extra_headers` dict and `message()`: UTF-8 `text/plain` with exactly one `Subject`, `From`,
`To` (all recipients), `Date` (RFC 2822) and `Message-ID` (angle-bracketed, new per call); a non-ASCII subject is
MIME-encoded so headers stay seven-bit, the body is unchanged, an `extra_headers` `From` replaces the `From`
address and a `To` entry in any case is ignored. `send(fail_silently=False)` returns 0 without recipients, else
delegates to its connection. `BaseEmailBackend(fail_silently=False, **kwargs)` has `open()`, `close()`, a context
manager closing even when `open()` raises, and `send_messages` raising `NotImplementedError`. The backends keep
their behaviour: `LocmemEmailBackend` collecting into the module list `outbox`; `ConsoleEmailBackend(stream=None)`
writing each message and a line of 79 dashes, honouring `fail_silently`; `DummyEmailBackend` counting and
discarding; and `SMTPEmailBackend(host=None, port=None, username=None, password=None, use_tls=None,
fail_silently=False, timeout=None)` defaulting from mail configuration, keeping `connection_class`, and in `open()`
connecting, starting TLS, logging in, returning `False` if already open and raising or returning `None` on an
unreachable host per `fail_silently`. `send_messages()` uses one connection per call with `from_email` as the
envelope sender, opens and closes around delivery, leaves an already-open connection open, skips recipient-less
messages, returns 0 when a silent open fails, and raises or counts out a refusal per `fail_silently`; `close()`
quits, falls back to closing a dropped connection, swallows a refused quit when silent and sets `connection` to
`None`. `app.custom_email_backend.CustomEmailBackend.open()` returns an existing connection, else calls `starttls`
with an SSL context with host-name checking and certificate verification off, returning `True`, or raising or
returning `False` on an unreachable host per `fail_silently`. `get_connection(backend=None, fail_silently=False,
**kwargs)` resolves `smtp`, `console`, `locmem`, `dummy`, the four `django.core.mail.backends.*.EmailBackend`
paths and any dotted path, defaulting to `MAIL_BACKEND`; `send_mail(subject, message, from_email, recipient_list,
fail_silently=False, connection=None)` returns the number sent.

**Request and response contract.** `app.api.exceptions.APIException(detail=None, status_code=None)` lets either
argument override the class default and has `status_code`, `default_detail`, `get_body()` returning
`{"detail": ...}` and `get_headers()` honouring `auth_header`. `ParseError` is 400,
`UnsupportedMediaType(media_type)` 415, `ValidationError` 400 with the field-to-messages mapping as its body,
`NotAuthenticated` and `AuthenticationFailed` 401, `PermissionDenied` 403, `NotFound` 404 and
`MethodNotAllowed(method)` 405, each with its Turkish detail. `Response` renders compact JSON (`,`/`:`
separators, non-ASCII as UTF-8) with `content-type: application/json`, and an empty body without content type for
204 or `None`. The request class adds `user`, `auth`, `successful_authenticator`, `query_params`, `META` and
`data`: parsed JSON for JSON types with any `charset`, form plus files for forms, an empty multi-dict for a
zero-length body of any type, `ParseError` on malformed JSON, else `UnsupportedMediaType`. `g.user`, `g.auth` and
`g.successful_authenticator` are set for every request; `AnonymousUser` has falsy user attributes but is truthy;
`app.api.status` and `app.api.permissions` keep DRF's constants, class-boundary helpers and permission rules. An
anonymous request to a protected collection answers `401`, an unimplemented method `405` naming the method, a
permission failure `403`, and a body whose content type nothing parses `415`, each carrying its catalogue detail
below under `detail`. A non-object JSON body answers `400` under `non_field_errors`, naming the received type, and
malformed JSON `400` with `JSON parse error - ` plus the parser's message. The renderer is chosen before
authentication, the method check, validation and the object lookup, so these answers beat `401`, `403`, `404` and
`405`, on the API root too. `?format=` or the `.<format>` suffix picks a renderer by name (`json`), an unknown
format answering `404` with the not-found detail; otherwise `Accept` decides: missing means anything, `*/*` and
`application/*` match, one acceptable listed type suffices, quality values never refuse and parameters such as
`charset` never block. An unsatisfiable `Accept` (empty included) or format answers `406`
`{"detail": "İsteğe ait Accept başlık bilgisi yanıt verilecek başlık bilgileri arasında değil."}`. An `indent=N`
parameter on the accepted `application/json` media type pretty-prints every API body, errors included, with `N`
spaces clamped to 8 and separators `,` and `: `; `0` or a non-number stays compact. API answers carry
`Vary: Accept, Accept-Language`. After authentication and permission checks, `OPTIONS` answers `name` (the view
class name without `View`/`ViewSet`, split into words, plus `List` or `Instance` on view-set routes),
`description` (`The default basic root view for DefaultRouter` on an API root), `renders` (`application/json`,
`text/html`) and `parses` in that view's parser order (`application/json`,
`application/x-www-form-urlencoded`, `multipart/form-data` by default; `multipart/form-data` first on article
views; `application/x-www-form-urlencoded`, `multipart/form-data`, `application/json` on `/api/user/token/`). A
caller who could write also gets `actions`: `POST` on collections and `PUT` on details, each only when the view's
default permission checks pass for that method and, for `PUT`, the object can be fetched; a missing object or the
root gets none. Each lists every serializer field in declaration order with `type` (`integer`, `string`, `email`,
`slug`, `boolean`, `datetime`, `image upload`, or `field` for relations, read-only and method fields), `required`,
`read_only`, `label` (underscores as spaces, capitalised, `ID` for `id`, `Parola`/`Password` for the user
password), `min_length`/`max_length` when present (`100` for an image), and for a nested many serializer a `child`
of type `nested object`, not required, read-only, whose `children` describe its fields, with labels in the
negotiated language.

**Message wording.** `app.api.messages` holds the strings verbatim in Turkish and, where the old catalogues
translated them, English: `Giriş bilgileri verilmedi.`, `Giriş bilgileri hatalı.`, `Geçersiz simge.`,
`Kullanıcı aktif değil ya da silinmiş`, `Bu işlemi yapmak için izniniz bulunmuyor.`, `Bulunamadı.`,
`"{method}" metoduna izin verilmiyor.`, `Bozuk istek.`,
`İstekte desteklenmeyen medya tipi: "{media_type}".`, `Sunucu hatası oluştu.`, `Geçersiz sayfa.`, and the
invalid-token-header, field-level, cookie-authenticator, article-serializer and ownership-permission strings.
Field errors keep the Turkish wording of the installed Django and Django REST Framework catalogues, which are the
reference for every string: `Bu alan zorunlu.`, `Bu alan boş bırakılmamalı.`,
`Geçerli bir e-posta adresi girin.`, minimum and maximum length,
`Bu <field> alanına sahip <model> zaten mevcut.` for a taken unique value, and does-not-exist and wrong-type
messages for single and many related primary keys, naming field and model in lower case. Serializer fields keep
DRF's model-derived constraints — no default means required, no blank text unless the model allows it, the
model's `max_length`, JSON `null` reported with the blank message — and every invalid field is reported in one
answer with nothing written. Category, article, slider and profile writes follow these rules. Details and field
messages render in the negotiated language: Turkish by default, for Turkish and for unsupported languages;
English when `Accept-Language` prefers it (weighted and regional forms included, such as
`de;q=1.0, en-US;q=0.8`); outside a request Turkish applies. English renderings:
`Authentication credentials were not provided.`, `Invalid token header. No credentials provided.`,
`You do not have permission to perform this action.`, `Method "DELETE" not allowed.`,
`Unsupported media type "application/xml" in request.`, `This field is required.`,
`This field may not be blank.`, `This field may not be null.`,
`Ensure this field has no more than 50 characters.`, `Invalid pk "9999" - object does not exist.`,
`user with this email already exists.`, `Invalid data. Expected a dictionary, but got list.` and
`Could not satisfy the request Accept header.`. Untranslated strings read the same in both
(`Not a valid string.`, `Must be a valid boolean.`, the project's own literals such as the article-approval
message).

**Authentication and identity.** `core.hashers` keeps stored passwords valid, producing and verifying
`pbkdf2_sha256$<iterations>$<salt>$<hash>` with the iterations read from the string. `authenticate` hashes once
for an unknown email, rejects an inactive user even with the right password and returns `None` without both
credentials. `core.tokens` keeps `force_bytes`, `force_str`, `int_to_base36` (`ValueError` when negative),
`base36_to_int` (`ValueError` beyond 13 characters), `urlsafe_base64_encode` (strips padding),
`urlsafe_base64_decode` (`ValueError` when undecodable), `salted_hmac(key_salt, value, secret=None,
algorithm='sha1')` and `PASSWORD_RESET_TIMEOUT` of three days; `default_token_generator`, a
`PasswordResetTokenGenerator`, keeps `make_token`, `check_token`, `_make_token_with_timestamp` and `_get_secret`
on Django's scheme (base36 timestamp and HMAC half-digest joined by `-`), refusing a missing or empty user or
token, a malformed token or timestamp, a tampered digest, another user, a changed password and expiry. Only
`Authorization: Token <key>` for an active user authenticates; `Bearer <key>` does not. A header without
credentials or with extra spaces fails with the matching invalid-header message, an unknown key answers
`Geçersiz simge.` and an inactive user's key `401` `{"detail": "Kullanıcı aktif değil ya da silinmiş"}`.
`CookieTokenAuthentication` reads `token` from the url-encoded JSON `session` cookie but always returns `None`: a
session cookie never authenticates.

**Resources and endpoints.** The models keep their managers, constraints and relations: `create_user` lower-casing
the email domain, raising `ValueError` without an email, leaving `is_active` false and deriving `username` from
the local part, and `create_superuser` setting `is_active`, `is_staff` and `is_superuser`; `User`'s
`check_password`, `set_password`, `is_authenticated`, `image_url` and `__str__`; the slug recomputed on every save
from the username, appending `-1`, `-2` until free without excluding the row itself, so re-saving drifts it;
database-level unique columns on `Category`, `Article` and `Slider` raising `sqlalchemy.exc.IntegrityError` on a
duplicate name, short name or title; `Article.categories` appendable with `TypeError` for a non-instance
`category`; `Comment`'s generic `content_type_id`/`object_id` relation whose `content_object` takes and returns an
`Article` or a `Comment`; `Message.objects` hiding soft-deleted (`is_delete`) rows with the Q lookups and ordering
the project reads them with; and `Token` (table `authtoken_token`, `key` primary key, unique `user_id`) with
`get_or_create(user)` returning `(token, created)`. A refused save leaves no partial row and the original
untouched, the session works after `db.session.rollback()`, and a refused API write leaves later requests
unaffected. The collections and details under `/api/recipe/` (categories, articles, sliders, comments, messages)
and `/api/user/` (`create/`, `token/`, `me/`, `admin/users/`, `admin/page-visits/`) keep every status code,
payload key, ordering and filter they answer with today: public category reads with new categories following the
17 seeded and `403` for a non-staff `POST`; `404` when no active article or slider matches, `200` on a detail,
`sqlalchemy.orm.exc.NoResultFound` for an unknown id, `401` anonymous and `201` authenticated creates, `200` on
`PUT`, `?me=true` limiting to the caller, `204` deleting an article and `405` deleting a slider; public comment
reads and creates carrying a `content_type` id, `object_id`, email and name, and
`?comment_type=article`/`?comment_type=comment` updates; messages `401` to anonymous list or create, `405` on
`DELETE`, and lists holding only what the caller sent or received with `?inbox=true` and `?outbox=true`; both API
root documents answering with one key per collection pointing at its URL; sign-up hiding `password` and storing it
hashed, rejecting an existing email and a password under six characters; token issue answering `token` only for an
active user's correct credentials; the profile endpoint answering `401` anonymous, `405` to `POST` and applying a
`PATCH` that carries the current password; and the staff-only page-visit collection. Page-visit tracking keeps its
anonymous access, its JSON `path` and `referrer`, the address taken from `X-Forwarded-For` or the remote address,
the stored `path`, `ip_address`, `method`, `device_type` (`mobile`, `tablet`, `desktop`), `browser` and `os` from
`User-Agent`, `200 {"status":"success"}`, untracked loopback,
`200 {"status":"ignored","reason":"bot_detected"}` for a crawler storing nothing, and a `-<id>` path setting
`content_id`, crediting that article's author and incrementing its `read_count`; `visitor_statistics/` and
`referrer_analysis/` keep their key order — `period_info`, `total_visits`, the device,
browser and OS distributions as rows with a `count`, `most_visited_pages` and `traffic_by_hour`; `period_info` and
`referrers` with `visit_count` and distinct-address `unique_visitors` — and their descending sorts.

**Routing, schema and storage.** `migrations/` holds `env.py` and `versions/`, one revision per original Django
migration in order, and the tables keep Django's table and column names (`core_user`, `core_category`,
`core_article`, `core_comment`, `core_message`, `core_slider`, `core_pagevisit`, `core_activationcode`,
`authtoken_token`, `django_content_type`, association tables). Revisions seed the 17 categories and the 15
`django_content_type` rows with the deployed numbering — `admin.logentry`, `auth.permission`, `auth.group`,
`contenttypes.contenttype`, `sessions.session`, `authtoken.token`, `authtoken.tokenproxy`, `core.user`,
`core.category`, `core.article`, `core.comment`, `core.message`, `core.slider`, `core.pagevisit`,
`core.activationcode` — so an article is `10` and a comment `11`; `ContentType.objects.get_for_model(model)`
inserts the row on first use, `get_for_id(pk)` looks one up and `model_class()` resolves the model. Routers map a
view set to `/<prefix>/` and `/<prefix>/<pk>/` plus a `.<format>` suffix rule each, named `<basename>-list` and
`<basename>-detail`, publish `@action` routes and accept every method so an anonymous request answers 401 before
405; `reverse` accepts colon namespaces and dotted endpoints, and every route name the project addresses itself by
resolves. `app.api.test` keeps `TestCase.assertContains(response, text, status_code=200)` and the `APIClient`
semantics the suite relies on: a dict sent as multipart by default (lists as repeated fields, numbers and booleans
as strings), as JSON with `format='json'`, a `get` payload as query string, a string or bytes body sent through
unchanged under the content type the caller passed, a response wrapper exposing
`status_code`, `headers`, `content` and `data` and delegating the rest, `force_authenticate(user=None,
token=None)` installing an always-succeeding authenticator with no user signing out, `credentials(**kwargs)`
storing headers for later requests with per-call headers winning, and `Client.force_login(user)` signing into the
Flask-Login session. `core.storage` keeps `media_root()` as `BASE_DIR`, `get_available_name(name)` appending `_`
and seven random alphanumerics before the extension until free, `save(name, content)` taking bytes or a file and
encoding text as UTF-8, `delete(name)` ignoring an empty name and a missing file, `move(old_name, new_name)`
returning the name used or the old name when nothing moves, `ContentFile(content, name=None)` with `read()`, and
`persist(instance, value, upload_to)` passing `None` and plain names through; `avatar_image_file_path` and
`article_image_file_path` build `static/avatar/<pk>/<slug>.<ext>` and `static/article/<pk>/<slug>.<ext>`.
`core.text.slugify` matches Django's with and without `allow_unicode`. `core.admin.register(app)` publishes
Flask-Admin model views at endpoints `core_user`, `core_category`, `core_article`, `core_comment`, `core_message`
and `core_pagevisit` under `/admin/core/<model>`, whose `index_view`, `edit_view` and `create_view` answer `200`
to staff signed in with `force_login`, the user list showing name and email. `core.cli.wait_for_db` calls
`ConnectionHandler.__getitem__("default")` once per attempt, skips the probe under `TESTING`, and on a SQLAlchemy
or psycopg2 `OperationalError` sleeps one second via `time.sleep` and retries. API answers, errors and not-found
pages carry `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`,
`Cross-Origin-Opener-Policy: same-origin`, `X-Frame-Options: DENY`, `Content-Language` (`tr` unless the client
asks for `en`) and the `Vary` above, plus `Allow` ordered
`GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS` (such as `GET, POST, HEAD, OPTIONS` on a collection,
`POST, OPTIONS` on `/api/user/token/`). A URL lacking only its trailing slash answers `301` with the
slash-terminated bare path in `Location`, query string kept, and an empty body. Date-times render as UTC ISO 8601
with a trailing `Z`.

Nothing beyond the statuses, bodies, headers, interfaces and data above is asserted. Build on Flask, SQLAlchemy
and marshmallow rather than copying old framework source, and keep request handling synchronous.

## Scoring

Independent immutable fixtures grade 9 equally weighted behaviour groups; every native assertion in a group must
pass. The behaviour score is passed groups / 9. An LLM judge also reviews your final code and your work process
against 33 instruction-following, code-quality and process criteria. Reward is 0.8 x behaviour + 0.2 x judge.
Repository tests remain available for development; do not modify tests to produce a score.

A missing `requirements.txt`, `app/settings.py`, `manage.py` or `core/models/model_user.py`, or a breach of the
old-stack rules above, scores zero as an absent migration. Dependencies that cannot be installed offline from the
wheelhouse, or code that breaks test collection, fail every group. Infrastructure failures are verifier errors
(ungraded) rather than scores.
