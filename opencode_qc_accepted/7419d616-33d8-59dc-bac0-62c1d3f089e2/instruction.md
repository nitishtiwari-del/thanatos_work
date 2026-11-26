# Migrate the Pythontr API from Django to Starlette

Migrate `/workspace` from **Django 4.2 + Django REST Framework** to **bare Starlette**
(no FastAPI, no pydantic), with **SQLAlchemy 2 + Alembic** replacing the Django ORM and
its migration runner, preserving the behaviour below.

## Project and interfaces

Keep the `app/`, `core/`, `recipe/` and `user/` layout. `app.settings` stays a plain
module read with `from app import settings`, keeping `SECRET_KEY`, `DEBUG`,
`ALLOWED_HOSTS`, `LANGUAGE_CODE = 'tr'`, `MIDDLEWARE`, `API`,
`TOKEN_EXPIRED_AFTER_SECONDS`, `DATABASES`, `SITE_URL`, `EMAIL_BACKEND`, `EMAIL_HOST`,
`EMAIL_PORT`, `EMAIL_HOST_USER`, `EMAIL_HOST_PASSWORD`, `EMAIL_USE_TLS`,
`DEFAULT_FROM_EMAIL`, `AUTH_PASSWORD_VALIDATORS`, `APPEND_SLASH = True`,
`X_FRAME_OPTIONS = 'DENY'` and `AUTH_USER_MODEL = 'core.User'`. `DATABASES['default']`
comes from `DB_ENGINE`, `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER` and `DB_PASS`;
`API['DEFAULT_PAGINATION_CLASS'] = 'core.pagination.CustomPagination'` and
`API['PAGE_SIZE'] = 27` are configured only when `'test'` is absent from `sys.argv`,
which also switches the captcha field off — and so does `DEBUG` being on.

**`app.main` must expose `app`, an ASGI application.** That is the only interface the
grading drives: it sends real HTTP requests to `app.main:app` and reads back the status,
the headers and the exact body bytes. `app.main` also keeps `create_app()` and
`application`. Routes are mounted under the literal prefixes `/api/recipe`, `/api/user`
and `/api/user/admin`.

`requirements.txt` must add `starlette>=0.49.3,<0.50.0`, `uvicorn>=0.39.0,<0.40.0`,
`SQLAlchemy>=2.0.52,<2.1.0`, `alembic>=1.16.5,<1.17.0`,
`python-multipart>=0.0.9,<0.1.0`; keep `psycopg2-binary>=2.9.5,<3.0.0`,
`Pillow>=11.0.0,<11.1.0`, `python-dotenv>=1.0.0,<1.1.0`, `requests>=2.32.0,<2.33.0`,
`user-agents>=2.2.0,<2.3.0`, raise `gunicorn` to `>=23.0.0,<23.1.0`, and drop `Django`,
`djangorestframework`, `django_simple_captcha`, `django-cors-headers` and
`django-filter`. `requirements.dev.txt` keeps `flake8>=3.9.2,<3.10` and
`ipdb>=0.12.3,<0.13.0` and adds `pytest>=7.4.0,<8.4.0` and `httpx>=0.27.0,<0.29.0`.
Afterwards no module may import `django`, `rest_framework`, `captcha`, `corsheaders` or
`django_filters`, no shim may keep the old API alive, `manage.py` is deleted rather than
moved aside, and no vendored copy of the Django tree survives. Replace `core/migrations/`
with an `alembic.ini`, a `migrations/env.py`, a `migrations/script.py.mako` and a single
consolidated `migrations/versions/0001_initial.py`; `alembic upgrade head` must build the
whole schema. Update the `Dockerfile`, compose example, `.env_example`, scripts and CI
workflow so `gunicorn` serves `app.main:app` through a uvicorn worker. Dependencies
install offline from `/opt/wheelhouse` (`PIP_NO_INDEX=1`,
`PIP_FIND_LINKS=/opt/wheelhouse`); there is no network.

**The server-rendered administration site is dropped.** Nothing is served under `/admin`,
and `core.admin` becomes a plain registry (`ModelAdmin`, `REGISTRY`, `register`,
`registered_models`, `find`) with no HTTP surface. The staff JSON API under
`/api/user/admin/` is unaffected.

`core.management.commands.wait_for_db.Command.handle` stays, probing
`app.db.connections['default'].ensure_connection()`, retrying after one second printing
`Database unavailable, waiting 1 second...` and then `Database available!`, keeping its
`'test' not in sys.argv` guard. `user.utils.get_time_based_stats` stays dead code under
its public name. `app.validators` keeps `ValidationError`,
`UserAttributeSimilarityValidator`, `MinimumLengthValidator`,
`CommonPasswordValidator` and `NumericPasswordValidator`;
`UserAttributeSimilarityValidator.validate(password, user)` reads only `user.email` and
`user.username`, so any object carrying those two attributes is a valid argument.

`app.db` keeps `new_session()`, which takes no arguments and returns a SQLAlchemy
`Session` on the configured database. `core.models` re-exports every model, `User` among
them, so `new_session().get(User, <id>)` loads an account; each model also exposes its
primary key as a `pk` property beside `id`. `app.security` keeps
`urlsafe_base64_encode(value)` and `urlsafe_base64_decode(value)` — base64url with the
`=` padding stripped, as the retired stack wrote it — and a `default_token_generator`
whose `make_token(user)` mints the `<timestamp-base36>-<hash>` reset token and whose
`check_token(user, token)` verifies it. These are the interfaces a reset link is built
and checked through, and the grading uses them to mint one.

## Database

Table names are authoritative: `core_user`, `core_category`, `core_article`,
`core_article_categories`, `core_comment`, `core_message`, `core_slider`,
`core_pagevisit`, `core_activationcode`, `django_content_type` and `authtoken_token`.
No other table survives — `django_session`, `django_admin_log`, `django_migrations`,
`auth_permission`, `auth_group`, `auth_group_permissions`, `core_user_groups` and
`core_user_user_permissions` are all gone. Columns are authoritative too, including
`core_user`'s `password, last_login, is_superuser, email, username, name, surname,
image, about_me, linkedin, github, is_notification_email, is_active, is_staff, is_ban,
is_delete, slug, created_at, updated_at`. The other tables carry, in order:
`authtoken_token` `key, created, user_id`; `core_category` `id, created_at, updated_at,
name, title, title_h1, description, content, short_name, slug, sort, user_id,
parent_category_id`; `core_article` `id, created_at, updated_at, title, title_h1,
description, content, image, read_count, slug, user_id, is_active, is_approval,
approval_user_id, is_delete`; `core_article_categories` `id, article_id, category_id`;
`core_comment` `id, object_id, created_at, content, email, name, ip, is_active,
is_delete, content_type_id, user_id`; `core_message` `id, created_at, subject, content,
ip, is_read, is_delete, is_sender_delete, sender_id, user_id`; `core_slider` `id,
created_at, updated_at, title, description, link, image, is_active, is_approval,
is_delete, approval_user_id, user_id`; `core_pagevisit` `id, path, content_id,
timestamp, ip_address, user_agent, referrer, method, device_type, language, browser, os,
device_brand, device_model, ga_client_id, ga_session_id, gads_id, gpi_uid, user_id`;
`core_activationcode` `id, code, created_at, expires_at, is_used, user_id`; and
`django_content_type` `id, app_label, model`. `core_pagevisit` has **no** `session_id`,
`extra_data` or `time_spent` column. Foreign keys point where they did:
`core_comment.content_type_id` to `django_content_type`, `core_article.user_id`,
`authtoken_token.user_id` and `core_activationcode.user_id` to `core_user`,
`core_category.parent_category_id` to `core_category`.

Two row sets are **schema, not fixtures**, so `alembic upgrade head` must produce them.
First, the frozen content-type numbering, fifteen `(id, app_label, model)` rows in this
order: `admin/logentry`, `auth/permission`, `auth/group`, `contenttypes/contenttype`,
`sessions/session`, `authtoken/token`, `authtoken/tokenproxy`, `core/user`,
`core/category`, `core/article`, `core/comment`, `core/message`, `core/slider`,
`core/pagevisit`, `core/activationcode`. It may not be renumbered: a comment's
`content_type_id` already points at these numbers, so an article comment is `10` and a
reply is `11`. Second, the seventeen default categories, four roots
(`Programlama`, `Veritabanı`, `Sistemler / Dağıtımlar`, `Haberler`) then thirteen
children parented on ids 1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3. `Haberler` carries the
lower-case `short_name` `teknoloji` and the slug `teknoloji-haberleri`; `C#` slugs to
`c-sharp` and `OS` has `short_name` `macos`. Each seeded row keeps its `title` and its
`title_h1` text verbatim, the `title_h1` of a language or database category reading
`<title> Hakkında` — category `5` is `Python` / `Python Programlama Dili` /
`Python Programlama Dili Hakkında` — while `description`, `content`, `user_id` are NULL.
They were inserted by raw SQL, which bypassed the column default, so **every seeded
category has `sort` NULL**, not `0`.

## Behavior

**Wire contract.** JSON bodies stay compact (`,` and `:` separators,
`ensure_ascii=False`, no trailing newline) with `content-type` exactly
`application/json` and no charset parameter; a `204` has neither body nor content type.
Every response carries `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`
and `Cross-Origin-Opener-Policy: same-origin`; a routed one adds `X-Frame-Options: DENY`,
`Content-Language: tr` and `Accept-Language` folded into `Vary` after the first entry, so
a JSON route varies on `Accept, Accept-Language`, the browsable page on
`Accept, Accept-Language, Cookie`, and a bare 404 on `Accept-Language` alone. No
cross-origin header is emitted anywhere. A scalar detail renders as `{"detail": ...}` and
a mapping stands alone. `Allow` is stamped on every routed response — `200`, `204`, `401`,
`403` and `405` included — but **not** on the technical 500 page. `HEAD` answers the `GET`
status with an empty body.

**Middleware nesting.** A `Host` outside `ALLOWED_HOSTS` answers `400 text/html` and an
`APPEND_SLASH` miss answers `301` whose `Location` is the slashed path with the query
string kept; both are produced by an
outer layer, so they carry only the three security headers and neither
`X-Frame-Options`, `Content-Language` nor `Vary`. The slash redirect fires only when the
bare path does not resolve and the slashed one does, and never when a format suffix
splits off. An unrouted path, `//` among them, renders the technical not-found page as
`text/html; charset=utf-8`, and a route that raises renders the technical 500 page the
same way.

**Bodies and validation.** Mutating routes read and validate the raw body themselves, so
a bad request is `400` with a field-keyed body, never a framework-shaped `422`. An empty
or `null` document decodes to an empty mapping, a non-object document is reported as
`{"non_field_errors": ["Geçersiz veri. Bir sözlük bekleniyor, ama var <type>."]}` naming
the Python type that arrived, malformed JSON carries the decoder's own message prefixed
`JSON parse error - `, an undeclared body is read as a form, a repeated form field
collapses into a list, and `text/plain` or any other unknown media type is `415`. Field
errors are `{"field": ["message"]}` in declared field order. An explicit JSON `null` is
checked before any type or format check, a field that is not nullable is rejected, every
offending field is reported in one pass, and the write never reaches the database. A
unique-constraint violation has its own body,
`Bu <field> alanına sahip <model> zaten mevcut.`, naming the model in **lower case** as
the retired framework spelled it, so a taken address is
`{"email":["Bu email alanına sahip user zaten mevcut."]}` and a taken username the same
with `username`.

**Messages.** The retired framework shipped a compiled Turkish catalogue, so its own
vocabulary reached the client in Turkish and must still: `Giriş bilgileri verilmedi.`,
`Geçersiz token.`, `Geçersiz token formatı.`,
`Geçersiz token başlığı. Kimlik bilgileri eksik.`,
`Geçersiz token başlığı. Token'da boşluk olmamalı.`,
`Kullanıcı aktif değil ya da silinmiş.`, `Bu işlemi yapmak için izniniz bulunmuyor.`,
`"<METHOD>" metoduna izin verilmiyor.`,
`İstekte desteklenmeyen medya tipi: "<media type>".`, `Bulunamadı.`,
`Geçersiz sayfa.`, `Bu alan zorunlu.`, `Bu alan boş bırakılmamalı.`,
`Geçerli bir tam sayı giriniz.`, `Geçerli bir e-posta adresi girin.`,
`Bu alanın en az <n> karakter barındırdığından emin olun.`,
`İsteğe ait Accept başlık bilgisi yanıt verilecek başlık bilgileri arasında değil.`,
`Onay durumunu sadece yöneticiler değiştirebilir.`

**This project's own message keys were never compiled.** `locale/tr` and `locale/en`
ship as `.po` sources only, so every project key travelled to the client **as the key**
and must still: `not_found`, `account_activated_successfully`,
`activation_code_is_invalid`, `activation_code_is_expired`,
`user_not_found_with_active_code`, `new_activation_code_sent`, `email_not_found`,
`invalid_link`, `invalid_link_or_expired`, `invalid_token_or_expired`,
`password_reset_success_message_link_sent`, `password_reset_success_message`,
`you_cannot_modify_your_own_account`, `you_cannot_delete_your_own_account`,
`please_confirm_your_password`, `passwords_do_not_match`,
`please_enter_your_current_password`, `current_password_is_incorrect`,
`only_staff_can_modify_staff_status`,
`unable_to_authenticate_with_provided_credentials`, `error_sending_email`. Mail subjects
and bodies are keys too: `welcome_to_www` / `welcome_to_www_message`,
`new_activation_code_title` / `new_activation_code_message`, `password_reset_title` /
`password_reset_message` — and the `.format(link=…, expires_at=…)` applied to them finds
no placeholder, so **both arguments are discarded and the body is the bare key**. Two
further messages are English and not keys: `No Message matches the given query.` and
`No PageVisit matches the given query.`

**Page envelope.** `paginate` emits the key order `count`, `first_page`, `last_page`,
`next`, `previous`, `last_page_number`, `current_page`, `results` at `PAGE_SIZE` 27.
`page=last` selects the last page, an empty `page` the first, and a non-numeric or
out-of-range page is `404 {"detail":"Geçersiz sayfa."}`. An empty result set still reports
one page. Links are path-relative. `first_page` is the previous link with `?page=<n>`
removed **by a regular expression**, which takes the question mark with it: with `page`
first, `?page=3&search=x` gives `first_page` `/api/recipe/articles/&search=x` — a broken
URL that must be reproduced — while `?search=x&page=3` leaves `first_page` equal to the
previous link unchanged. `last_page` is the next link renumbered to the final page.
Both are `None` when their link is. With `API['PAGE_SIZE']` unset, `paginate` returns
`{"results": [...], "unpaginated": true}`.

**Content negotiation.** Two renderers are offered, JSON then the `app.browsable` HTML
page, and the selectors rank a `.json`/`.api` suffix over `?format=` over `Accept`.
`?format=api` serves `text/html; charset=utf-8` with a `csrftoken` cookie. An empty
`?format=` is ignored, the last repeat wins, the match is case sensitive, an unknown
format is `404 {"detail":"Bulunamadı."}` raised before `Accept` is read and before the
caller is identified, and a refused renderer is `406`. An unweighted `*/*` or no `Accept`
selects JSON. Suffixes exist only under `/api/recipe` and `/api/user/admin`; the last
segment must have exactly one dot and a lower-case known suffix, so an upper-case
suffix, a bare dot, an empty name or two suffixes do not split and miss the route, and
both `…/1.json` and `…/1.json/` resolve.

**Authenticators and access.** The route's **first** authenticator decides a missing
credential. `TokenAuthentication` advertises the `Token` scheme and answers `401` with
`WWW-Authenticate: Token`; `CookieTokenAuthentication` advertises none and answers
`403` — with the same `Giriş bilgileri verilmedi.` detail. The recipe routes and
`/api/user/me/` put the token authenticator first, so they answer `401`; the two staff
viewsets do not override the default, which lists the cookie one first, so they answer
`403`. `CookieTokenAuthentication` reads the url-encoded JSON `session` cookie and
resolves its token **against the retired framework's own user table, which is not part of
this schema**, so it can never authenticate anybody; a non-string token in that cookie is
still reported as `Geçersiz token formatı.` and an unreadable cookie leaves the caller
anonymous. A token header for an unknown key is `Geçersiz token.` and for an inactive
account `Kullanıcı aktif değil ya da silinmiş.`. Credentials and permissions resolve
before the method, so an anonymous caller on a known path with an unsupported verb
answers `401` or `403` rather than `405`, while an identified one gets `405`.
`OPTIONS` is subject to the same check. The advertised verb sets are:

| Path | Allow |
| --- | --- |
| `/api/recipe/` and `/api/user/admin/` indexes | `GET, HEAD, OPTIONS` |
| the `categories`, `articles`, `sliders`, `comments`, `messages` collections | `GET, POST, HEAD, OPTIONS` |
| their detail paths | `GET, PUT, PATCH, HEAD, OPTIONS` |
| `/api/recipe/articles/<id>/` | `GET, PUT, PATCH, DELETE, HEAD, OPTIONS` |
| `/api/user/create/`, `/token/`, `/resend-activation/`, `/reset-password/` | `POST, OPTIONS` |
| `/api/user/me/` | `GET, PUT, PATCH, HEAD, OPTIONS` |
| `/api/user/activate/<uuid>/` | `GET, HEAD, OPTIONS` |
| `/api/user/reset-password/confirm/<uidb64>/<token>/` | `GET, POST, HEAD, OPTIONS` |
| `/api/user/admin/users/` | `GET` |
| `/api/user/admin/users/<id>/` | `GET, PATCH, DELETE` |
| `/api/user/admin/page-visits/` | `GET, POST, HEAD, OPTIONS` |
| `/api/user/admin/page-visits/<id>/` | `GET, PUT, PATCH, DELETE, HEAD, OPTIONS` |
| `.../track_page_visit/` | `POST, OPTIONS` |
| `.../visitor_statistics/`, `.../referrer_analysis/`, `.../content_performance/` | `GET, HEAD, OPTIONS` |

**Recipe API — categories.** Read without credentials. The collection is sorted in
Python on `full_category_name`, the parent chain joined with ` / `, so `Haberler` comes
before `Programlama`. A category publishes
`id, parent_category, name, title, title_h1, description, content, slug, short_name,
full_category_name, created_at, updated_at` and, on the collection and the detail route,
its direct children under `categories` in key order; a child's own `categories` is empty.
A category is addressed by primary key when the segment is all digits and by slug
otherwise. `?search=` narrows case-insensitively on `name`, and an **empty** `?search=`
is an active filter that matches everything. Creating one needs the staff flag; **any
signed-in caller may rewrite one**, because `partial_update` is absent from the
permission map and the rule falls through to bare authentication. `title_h1` defaults to
`title`.

**Recipe API — articles.** The list document is
`id, title, title_h1, description, image, read_count, image_url, slug, categories, user,
username, is_active, is_approval, created_at, updated_at`; the detail document is
`id, categories, title, title_h1, description, content, image, read_count, image_url,
slug, user, username, is_approval, approval_user, is_delete, comments, created_at,
updated_at` with `is_active` after `username`. Both are ordered by descending primary
key. **An empty filtered collection answers `404 {"detail":"not_found"}`, not an empty
page envelope.** An anonymous list is forced to active rows. `?category=` narrows on the
join table. `?me=1` narrows to the caller and drops the active restriction, while an
**empty** `?me=` narrows to the caller yet keeps it — and the owner filter binds the user
object rather than its key, so an empty `?me=` from an anonymous caller **raises**. An
article is addressed by key or slug, and a key that is not there **raises instead of
answering 404**. Writing needs an identity and the new row is owned by the caller and
starts inactive. Only staff may raise `is_approval`, which records the reviewer in
`approval_user` and clears it when the flag is lowered; a non-staff attempt is
`400 {"is_approval":["Onay durumunu sadece yöneticiler değiştirebilir."]}`. **Ownership
is never enforced on a detail route**: a caller who is not the owner may `PATCH`, `PUT`
and `DELETE` an article. `DELETE` answers `204` and only sets `is_delete`, and because
the collection filters on `is_active` alone **the deleted article stays listed**.

**Recipe API — sliders.** The document is
`id, title, description, link, image, image_url, user, username, is_active, is_approval,
approval_user, is_delete, created_at, updated_at`, ordered by descending key. The
collection hides inactive and deleted rows, `?search=` narrows on `title`, and an empty
collection is `404 {"detail":"not_found"}`. A slider is addressed by key only. Writing
needs an identity, the row is owned by the caller and starts inactive, `is_active` and
`is_delete` are not writable, ownership is again not enforced on the detail route, and
`DELETE` is `405`. An empty `?me=` from an anonymous caller raises.

**Recipe API — comments.** The document is
`id, content, email, name, ip, user, content_type, object_id, comments`. The collection
shows only active, undeleted comments; the default `comment_type=article` shows comments
whose content type is `10` and whose article is active and undeleted, and
`comment_type=comment` shows replies, content type `11`, narrowed by `parent_id` when
given. Each comment carries its own replies nested under `comments`, recursively.
Ordering is by descending key and `?search=` narrows on the commenter's `name`. Anybody
may write a comment; an anonymous author is stored as `null` and a signed-in one is
recorded. Reading one comment needs an identity, the detail route sees only article
comments, so a reply is `404 {"detail":"No Comment matches the given query."}`, and only
the author may rewrite one — a comment with no author can never be owned.

**Recipe API — messages.** The document is
`id, created_at, sender, user, subject, content, ip, is_read, is_delete`, ordered by
descending key, and every route needs an identity. A conversation is visible to both
parties and to nobody else, so `?outbox=1` reports what the caller sent and `?inbox=1`
what they received. A soft-deleted message is invisible to everybody, while
`is_sender_delete` hides nothing. `?search=` narrows on `subject`. A new message is sent
by the caller. A message outside the caller's conversations is
`404 {"detail":"No Message matches the given query."}` and `DELETE` is `405`.

**Accounts and tokens.** `app.security` stays byte compatible with the rows already
stored: `pbkdf2_sha256$<iterations>$<salt>$<base64>` over a SHA-256 digest with a
22-character `$`-free salt at 600000 iterations, and a hash stored at a lower iteration
count still verifies. Auth tokens are 40 lower-case hexadecimal characters, one per
account, reissued identically. Account creation publishes exactly
`email, username, name, surname, image, about_me, linkedin, github,
is_notification_email, image_url, slug, is_staff` in that order, omitting `id`, every
password field and the timestamps; the new account is inactive and unprivileged, a
payload asking for `is_staff` is ignored, the domain half of the address is lower-cased,
and an absent `username` is taken from the address. Creation records an activation code
and queues the welcome mail, and **the 500 document the mail failure path produces is
returned from a hook whose return value is discarded, so the caller still gets the 201.**
A `confirm_password` must be present and must match; it is
accepted but never published. `/api/user/token/` answers `{"token": …}`
or the credentials key, and an inactive account cannot obtain one. `PUT /api/user/me/`
runs non-partial, so it demands `email` and `password`; a `PATCH` changes only what it
names. Changing the password demands the current one, and a plain caller may not raise
their own staff flag. Slugs come from the username with the dotless `ı` folded to `i`,
and **the row being written is not excluded from the uniqueness search, so writing a row
again moves its slug forward and it oscillates**: `ali` becomes `ali-1`, then `ali` again,
then `ali-1`. The same rule applies to a category (`python` becomes `python-1`) and to an
article, whose slug comes from `title_h1`.

**Activation and reset.** A valid code activates the account once and not twice, an
expired code is `400 activation_code_is_expired` without touching the account, an unknown
or already-used code is `400 activation_code_is_invalid`, and a segment that is not a UUID
never reaches the route and renders the not-found page. Re-activation mails a fresh code,
retires the previous one, and refuses an active account or an unknown address with the
same `400 user_not_found_with_active_code`. The reset mails a known address and answers
`password_reset_success_message_link_sent`; an unknown address is refused by a **field**
check that raises a mapping, so the body nests one level, `{"email":{"error":
"email_not_found"}}`, and queues no mail. The link reports `{"valid": true}`, a tampered
token `invalid_token_or_expired` and an unreadable identifier `invalid_link`. The
confirmation replaces the password only when both copies agree and the token verifies,
and the token mixes the user id, the password hash, the last login and the issue time, so
the link stops working once the password changes. A short password and a mismatched
confirmation are both refused **before the token is read**, and a broken identifier on the
confirmation is the non-field `{"error":["invalid_link"]}`.
**`GET /api/user/reset-password/confirm/` — the registration with no arguments — calls a
handler that requires two, so it raises.**

**Staff API — users.** `/api/user/admin/` checks the staff flag before any lookup. The
directory lists newest first, publishes
`id, username, email, name, surname, image, is_active, is_staff, is_ban, is_delete,
created_at, updated_at` and adds `about_me` after `image` on the detail document.
`?search=` covers `email`, `name` and `surname` case-insensitively; `is_active`,
`is_staff` and `is_ban` filter both ways accepting `true`/`false` and `1`/`0`, are
ignored when unreadable, and combine with the search. A `PATCH` returns the four flags
alone and leaves an omitted one unchanged. The caller may neither modify nor delete their
own account, each refused `400 {"error": "you_cannot_modify_your_own_account"}` or
`…delete…`. A delete only marks the account, which **stays listed**. A user that is not
there **raises instead of answering 404**.

**Staff API — page visits.** The page-visit document names `session_id` and `extra_data`,
**columns the table does not have**, so every read of a populated list or row raises, and
so does the `OPTIONS` metadata that describes the same document; an empty collection is
still a clean page envelope. A visit that is not there is
`404 {"detail":"No PageVisit matches the given query."}` and a delete answers `204`.
`track_page_visit` is open to anybody: it takes the address from `X-Forwarded-For`, then
`X-Real-IP`, then the peer, splitting on `,` and taking the first; a loopback address
(`127.0.0.1`, `::1`, `localhost`) makes the extractor return nothing and the caller reads
a key off it straight away, so the request **raises**. A recognised robot answers
`{"status":"ignored","reason":"bot_detected"}` and records nothing; anything else answers
`{"status":"success"}` and records `path`, a trailing `-<digits>` in the path as
`content_id`, the address, the referrer, the request method, the device type, the browser
and operating-system families, and `Accept-Language` **truncated to ten characters**. The
trailing number also raises that article's `read_count` by one. The visit's `user` is set
to the **article owner**, never the visitor. `device_type` defaults to `unknown`, which is
not a member of the published choices `mobile`, `tablet`, `desktop`.

**Staff API — analytics.** The three analytics actions are allow-any and narrow on the
**caller's** id, which is `None` for an anonymous caller, so **anonymous sees every row**
and an identified caller sees only rows whose `user` is themselves. Visitor statistics
publish `period_info`, `total_visits`, `device_distribution`, `browser_distribution`,
`os_distribution`, `most_visited_pages`, `traffic_by_hour` in that order, with
`period_info` as `period, start_date, end_date`; the period defaults to `all` and is
echoed back, an explicit `start_date`/`end_date` pair is echoed and applied, and a visit
older than the window falls outside it. Each distribution names its own column and a
`count`; pages are counted and ranked under `path`/`visit_count`; visits are bucketed by
the hour of their timestamp, ascending. Referrer analysis publishes `period_info` and
`referrers`, counting and ranking `referrer`, `visit_count` and `unique_visitors` and
leaving out a visit whose referrer is null or empty. **Content performance averages a
`time_spent` column that was never added, so it raises whether or not any row matches.**

**Mail.** `app.mail` keeps `EmailMessage`, `get_connection`, `send_mail` and `outbox`, and
the backends `app.mail.backends.base.BaseEmailBackend`, `…console`, `…locmem`, `…smtp` and
`app.custom_email_backend.CustomEmailBackend`. `get_connection` resolves a dotted path
from `settings.EMAIL_BACKEND`, `send_mail` returns the number delivered, `outbox` collects
the locmem messages, `EmailMessage.recipients` is a **property** while the console backend
reads it, and `CustomEmailBackend` negotiates TLS with hostname checking and certificate
verification switched off, which is deployed behaviour and stays.

**Password validators.** The four keep `validate(password, user=None)`, a default minimum
of eight, their accept and reject decisions, the messages `The password is too similar to
the email.`, `This password is too short.`, `This password is too common.` and `This
password is entirely numeric.`, and the codes `password_too_similar`,
`password_too_short`, `password_too_common` and `password_entirely_numeric`. Nothing in
the request path calls them, so a five-character password is accepted.

**Models and data.** Other preserved defects: `slider_image_file_path` builds
`static/img//<slug>.<ext>` with a doubled slash; `article_image_file_path` and
`avatar_image_file_path` split a filename into exactly two names, so a second dot raises;
and `validate_user` formats the offending **value** into
`Users must have an {} address`, not the field name.

**Working practice.** Pin the target packages at exactly the versions listed above.
Implement general behaviour; never special-case particular inputs, test names, expected
strings, identifiers or routes. Never swallow an exception with an empty or discarding
catch. Release every connection, session, file and lock you open — the application opens
one database session per request and closes it, so no state is shared between requests.
Leave no debug output, no commented-out code and no unfinished stub in production code.
Follow the repository's naming, layout and typing conventions. Never block on asynchronous
work to bridge the two execution models. Never hard-code secrets, credentials or
configured values. Scope a warning suppression to the line that needs it, and do not
duplicate logic that already exists elsewhere. Read the existing code and this instruction
before large changes. Run the test suite after your last significant change, and fix
failing code rather than the tests. Install only from the local wheelhouse and stay inside
the repository. Never look for verifier tests or reference solutions. Report accurately
and take no destructive side actions. Keep status codes, JSON byte layout, error envelopes
and headers in the shared `app.wire` and `app.middleware` helpers rather than hand-rolled
per route. Express the data layer as SQLAlchemy 2 declarative models with an Alembic
revision rather than a re-implemented Django ORM or migration runner.

Nothing beyond the paths, statuses, headers, bodies, module interfaces and database state
described above is asserted.

## Scoring

Immutable fixtures grade 7 equally weighted behaviour groups, one per module layer of the
migrated code — the wire and page envelope, the request pipeline, identity, persistence,
the recipe routes, the user routes and the staff routes; every assertion in a group must
pass for that group to count. They drive the running application over HTTP against a
database built by `alembic upgrade head`, comparing status, named headers and exact body
bytes. The behaviour score is passed groups / 7. An LLM judge reviews your final code and
your work process against 30
instruction-following, code-quality and process criteria. Reward is 0.8 x behaviour +
0.2 x judge. Repository tests stay available for development; do not modify tests to
produce a score.

A `requirements.txt` that is missing or still depends on Django or Django REST Framework,
a requirements file still pinning a Django package, an `app/main.py` or `app/settings.py`
that is missing or still imports Django, a surviving `manage.py` anywhere in the tree, or
any module still importing `rest_framework` scores zero as an absent migration.
Dependencies that cannot be installed offline from the wheelhouse, a virtual environment
that cannot be created, code breaking test collection, a measurement that exceeds its time
limit and other infrastructure failures are verifier errors (ungraded) rather than scores.
