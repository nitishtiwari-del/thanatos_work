# TRUTH — zahgon/pythontr-api-django-to-starlette

Reference solution for `7419d616-33d8-59dc-bac0-62c1d3f089e2`.

- Upstream: `https://github.com/huseyinozdemir/pythontr_api`
- Base commit: `4e16226de6f99160264aa8f0eadec96983ceacab`
- Source stack: Django 4.2.16 + Django REST Framework 3.15.2
- Target stack: Starlette 0.49.3 + SQLAlchemy 2.0.52 + Alembic 1.16.5, served by
  gunicorn 23 through a uvicorn worker
- `solution/fix.patch`: 354 860 bytes, 116 files changed, 4399 insertions,
  4086 deletions. `git apply --check` exits 0 against a pristine base tree.
- The patch reproduces the reference tree apart from nine lines: `import logging`, a
  module logger and two `logger.warning` calls in `app/security.py`, and the same two
  lines plus three `logger.warning` calls in `user/routes.py`. They report the errors
  those five handlers absorb: the unparseable stored hash and the unparseable reset
  token that each answer `False`, and the three mail failures whose 500 document the
  calling route discards. No return value, status code, response body or preserved
  defect changes, and the migrated suite still scores 1.0 through the verifier image.

## What the migration does

| area | before | after |
|---|---|---|
| HTTP | DRF `ViewSet`s on a Django URLconf | `starlette.routing.Router` with one `View` subclass per endpoint in `recipe/routes.py`, `user/routes.py`, `user/admin/routes.py` |
| request pipeline | 8 Django middleware classes | `app/middleware.py`: `SecurityMiddleware` → `CommonMiddleware` → `XFrameOptionsMiddleware` → `LocaleMiddleware` → `ExceptionMiddleware` → `AllowHeaderMiddleware` → `SessionMiddleware` → `FormatSuffixMiddleware` → router |
| data | Django ORM + 10 Django migrations | SQLAlchemy 2 declarative in `core/models/`, one consolidated Alembic revision `migrations/versions/0001_initial.py` |
| serialisation | DRF serializers | explicit `serialize_*` functions in `recipe/schemas.py` and the route modules; field declarations in `app/parsing.py` |
| auth | DRF authenticators + `rest_framework.authtoken` | `app/authentication.py` + a `Token` model on the unchanged `authtoken_token` table |
| passwords | `django.contrib.auth.hashers` | `app/security.py`, byte compatible: `pbkdf2_sha256$600000$<22-char salt>$<b64>` |
| mail | `django.core.mail` | `app/mail/` with base, console, locmem and smtp backends |
| i18n | `django.utils.translation` | `app/i18n.py`, which returns the key, because the repository never shipped a compiled catalogue |
| admin | `django.contrib.admin` at `/admin` | **dropped**; `core/admin.py` is a plain registry with no HTTP surface |
| deployment | `app.wsgi:application` | `app.main:app`, an ASGI application |

Deleted: `manage.py`, `app/wsgi.py`, `app/asgi.py`, `core/migrations/`, `recipe/views/`,
`recipe/serializers/`, `recipe/urls.py`, `user/views.py`, `user/serializers.py`,
`user/urls.py`, `user/admin/views/`, `user/admin/serializers/`, `user/admin/urls.py`,
`app/urls.py` (replaced by a reverse table), `core/apps.py`, `recipe/apps.py`,
`user/apps.py`, `scripts/run-django-tests.sh`. No `from django` or `import django`
remains anywhere in the tree.

## Defects that are preserved

Every one of these is reproduced on purpose and stated in `instruction.md`. They were
read out of the base source and then CONFIRMED by running the base Django application
and recording its responses (`_gen/_work/pythontr_starlette/p1.out`, `p2.stdout`).

1. **Project message keys are never translated.** `locale/{tr,en}/LC_MESSAGES/django.po`
   exist with no compiled `.mo`, so every project key reached the client as the key.
   `app/i18n.py:gettext` returns its argument. Framework messages, which did have a
   compiled Turkish catalogue, are written out literally in `app/wire.py` and
   `app/parsing.py`. A mail body is the bare key, and the `.format(link=…, expires_at=…)`
   applied to it discards both arguments because the key has no placeholder.
2. **An empty article or slider collection is `404 {"detail":"not_found"}`**, while an
   empty comment collection is a clean `200` page envelope. Same framework, opposite
   answers. `recipe/routes.py` `ArticleCollection.get`, `SliderCollection.get`.
3. **A slug moves forward every time a row is written** because `get_slug` does not
   exclude the row being written, so it oscillates (`ali` → `ali-1` → `ali` → `ali-1`).
   `core/models/model_user.py`, `model_category.py`, `model_article.py`.
4. **Object-level ownership is never enforced on a recipe detail route**, because every
   `get_object` returns its row directly, and a row that is not there raises rather than
   answering 404. A stranger may `PATCH`, `PUT` and `DELETE` an article.
5. **`partial_update` is absent from every permission map**, so a `PATCH` falls through
   to bare authentication: any signed-in caller may rewrite a category.
6. **A deleted article stays listed**, because `DELETE` only sets `is_delete` while the
   collection filters on `is_active` alone.
7. **`CookieTokenAuthentication` can never authenticate anybody**: it resolves its token
   against the retired framework's own user table, which is not part of this schema. It
   also advertises no scheme, which is why the two staff viewsets answer `403` where the
   recipe routes and `/api/user/me/` answer `401` with `WWW-Authenticate: Token`.
8. **The page-visit document names `session_id` and `extra_data`**, columns the table
   does not have, so a populated read and the `OPTIONS` metadata both raise.
9. **Content performance averages `time_spent`**, also absent, so it raises even with no
   rows (`func.avg(getattr(PageVisit, 'time_spent'))` is evaluated while the statement is
   built, exactly as the Django aggregate was).
10. **The analytics actions narrow on the caller's id**, which is `None` for an anonymous
    caller, so anonymous sees every row — and a visit's `user` is the article owner, not
    the visitor.
11. **A visit from a loopback address raises**, because the extractor returns nothing and
    the caller reads a key off it immediately.
12. **`first_page` is built by deleting `?page=<n>` with a regular expression**, which
    takes the question mark with it, so `?page=3&search=x` yields the broken
    `/api/recipe/articles/&search=x` while `?search=x&page=3` is left unchanged.
13. **`GET /api/user/reset-password/confirm/`** — the registration with no arguments —
    reaches a handler that requires two and raises.
14. **A reset for an unknown address nests one level**, `{"email":{"error":
    "email_not_found"}}`, because the check is a field check that raises a mapping; the
    confirmation's non-field check raises a mapping too and does not nest.
15. **Account creation's mail-failure path returns a 500 document from a hook whose
    return value is discarded**, so the caller still gets the 201.
16. **`slider_image_file_path` emits a doubled slash** (`static/img//<slug>.<ext>`);
    `article_image_file_path` and `avatar_image_file_path` split a filename into exactly
    two names, so a second dot raises; `validate_user` formats the offending VALUE into
    `Users must have an {} address` rather than the field name.
17. **`PageVisit.device_type` defaults to `unknown`**, which is outside the published
    `DEVICE_TYPE_CHOICES`.
18. **The seventeen seeded categories carry `sort` NULL**, not the column default `0`,
    because the original insert was raw SQL that bypassed the default.
19. **The content-type numbering is frozen** and may not be renumbered; an article comment
    is `10` and a reply is `11`.
20. **`user.utils.get_time_based_stats` stays dead code** under its public name, and
    **nothing in the request path calls the password validators**, so a five-character
    password is accepted.

## Deliberate departures, and why

- **The server-rendered administration site is dropped.** Bare Starlette has no admin
  framework; reimplementing Django's templates would be inventing behaviour, not
  migrating it. Stated in `instruction.md`; no group grades it.
- **One consolidated Alembic revision** instead of ten. The ten Django revisions describe
  a history that no longer exists; the schema they end at is what matters, and the
  instruction says so.
- **The seed timestamp is fixed** at `datetime(2020, 1, 17, 20, 0, 0)` rather than
  `datetime.now()`, which the Django migration used. Nothing asserts it; the change
  removes a source of non-determinism from the oracle.
- **No Django-style `objects` / `QuerySet` facade is reimplemented.** Routes use
  SQLAlchemy 2 `select()` directly, which is what the judge's TS-02 criterion asks for.

## Determinism

- One SQLAlchemy session per REQUEST, opened and closed by `SessionMiddleware`. No
  module-level session and no object outliving a request, so the identity-map collision
  that flaked `e78cf512` cannot occur here.
- Every collection has an explicit `ORDER BY` with a primary-key tie-break. The category
  collection sorts in Python on `full_category_name`, which is unique across the seed.
  Analytics groupings are emitted through `sorted(...)` with a deterministic secondary
  key, never dict iteration order.
- No asserted value comes from a clock: the seed stamp is a constant and no test asserts
  an application-generated timestamp.
- Randomness (the 22-character salt, the 40-hex token) is asserted by shape and by
  round-trip over HTTP, never by literal value.

## Deliverables

| group | module boundary | node ids |
|---|---|---|
| D1 `app_wire_and_pagination` | `app/wire.py` and its `core/pagination.py` shim | 28 |
| D2 `app_request_pipeline` | `app/middleware.py`, `app/negotiation.py`, `app/parsing.py`, `app/browsable.py` | 38 |
| D3 `app_identity` | `app/authentication.py` and `app/security.py` | 24 |
| D4 `core_persistence` | `core/models/`, `migrations/versions/` and `app/validators.py` | 32 |
| D5 `recipe_routes` | `recipe/routes.py`, `recipe/schemas.py`, `recipe/filter_param.py`, `recipe/permissions.py` | 79 |
| D6 `user_routes` | `user/routes.py` and `user/utils.py` | 45 |
| D7 `admin_routes` | `user/admin/routes.py` | 44 |

7 groups, all `native`, 290 graded node ids, 410 test executions. Every group passes
against this reference solution.

The group axis follows the gold's own package layout. It was merged from an earlier
21-group cut on 2026-10-31 under Rule G4: the 21 groups were one per test file, which
left each group reachable by only one or two independent failure axes, so most groups
had no axis to fail on. Every node id was conserved in the merge; no test was added,
removed or weakened.
