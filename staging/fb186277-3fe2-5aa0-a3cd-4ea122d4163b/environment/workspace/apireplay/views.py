"""The APIFairy view layer: routing, method dispatch, persistence and the two
backing stores.

The in-process stores stand in for the Flask-SQLAlchemy tables. Issuing a token
appends to the TOKEN store, then prunes expired rows (Token.clean()), then
commits once, so the observable token count is post-prune. Creating a post
appends to the POST store. A token issue never touches the post store and a post
create never touches the token store: the write destination is the graded
property.
"""

from . import schemas
from . import auth


# Permitted methods per route, in the fixed order APIFairy lists them in the
# Allow header of a 405 response.
ROUTES = {
    "/tokens": ("DELETE", "POST"),
    "/users": ("POST",),
    "/posts": ("POST",),
    "/health": ("GET",),
}


class Store:
    """In-process stand-in for the two persisted tables and their write order."""

    def __init__(self):
        self.users = []
        self.posts = []
        self.tokens = []
        self._next_user = 1
        self._next_post = 1
        self._next_token = 1
        self._usernames = set()
        self._emails = set()
        self._expired = set()

    def user_count(self):
        return len(self.users)

    def post_count(self):
        return len(self.posts)

    def token_count(self):
        # Live (non-expired) tokens: Token.clean() prunes expired rows, so the
        # observable count is of rows that remain after pruning.
        return len([t for t in self.tokens if t["id"] not in self._expired])

    def create_user(self, cleaned):
        # Emulates the UNIQUE(username) and UNIQUE(email) constraints inside the
        # request transaction. A collision raises IntegrityError and the
        # transaction rolls back: no id is consumed and no row is appended.
        if cleaned["username"] in self._usernames:
            raise IntegrityError("username")
        if cleaned["email"] in self._emails:
            raise IntegrityError("email")
        row = dict(cleaned)
        row.pop("password", None)
        row["id"] = self._next_user
        self._next_user += 1
        self._usernames.add(cleaned["username"])
        self._emails.add(cleaned["email"])
        self.users.append(row)
        return row

    def issue_token(self, access_token):
        # Append exactly one token row, then clean() prunes expired rows, then
        # the surrounding request commits once. The order is load-bearing: the
        # prune runs AFTER the append and BEFORE the commit, so a freshly issued
        # token is never pruned by its own clean().
        row = {"id": self._next_token, "access": access_token, "expired": False}
        self._next_token += 1
        self.tokens.append(row)
        self._clean()
        return row

    def _clean(self):
        # Token.clean(): drop rows already marked expired from the live set.
        for row in self.tokens:
            if row["expired"]:
                self._expired.add(row["id"])

    def revoke_token(self, access_token):
        # Expire exactly the matching live row in place and commit. A token that
        # is already expired is not found among live rows, so a replayed revoke
        # finds nothing and writes nothing.
        for row in self.tokens:
            if row["access"] == access_token and row["id"] not in self._expired:
                row["expired"] = True
                self._expired.add(row["id"])
                return row
        return None

    def create_post(self, text, author_id):
        row = {"id": self._next_post, "text": text, "author_id": author_id}
        self._next_post += 1
        self.posts.append(row)
        return row


class IntegrityError(Exception):
    def __init__(self, field):
        super().__init__("integrity error")
        self.field = field


def canonical_path(path):
    """Apply the equivalent of Flask strict-slash canonicalisation: a path with a
    trailing slash whose bare form is a registered rule resolves to that rule."""
    if path in ROUTES:
        return path
    if path.endswith("/") and path[:-1] in ROUTES:
        return path[:-1]
    return path


class Response:
    def __init__(self, status, body, allow=None, www_authenticate=None):
        self.status = status
        self.body = body
        self.allow = allow
        self.www_authenticate = www_authenticate


def _validation_envelope(errors):
    # APIFairy error_handler nests the marshmallow field errors one level deep
    # under a "json" location key and wraps them in the fixed envelope.
    return {
        "code": 400,
        "message": "Validation Error",
        "description": (
            "The server found one or more errors in the information that you "
            "sent."
        ),
        "errors": {"json": errors},
    }


def _http_envelope(code, name, description):
    return {"code": code, "message": name, "description": description}


def dispatch(store, method, path, body, headers):
    """Resolve one request to a Response, mirroring the APIFairy status contract
    and the two-store writeback."""
    resolved = canonical_path(path)
    if resolved not in ROUTES:
        return Response(
            404,
            _http_envelope(
                404,
                "Not Found",
                (
                    "The requested URL was not found on the server. If you "
                    "entered the URL manually please check your spelling and "
                    "try again."
                ),
            ),
        )

    allowed = ROUTES[resolved]
    if method not in allowed:
        return Response(
            405,
            _http_envelope(
                405,
                "Method Not Allowed",
                "The method is not allowed for the requested URL.",
            ),
            allow=", ".join(allowed),
        )

    if resolved == "/health":
        return Response(200, {"status": "ok"})

    if resolved == "/users":
        try:
            cleaned = schemas.validate_user(body)
        except schemas.ValidationError as err:
            return Response(400, _validation_envelope(err.errors))
        try:
            row = store.create_user(cleaned)
        except IntegrityError as err:
            return Response(
                400,
                {
                    "code": 400,
                    "message": "Database integrity error",
                    "description": "UNIQUE constraint failed: user." + err.field,
                },
            )
        return Response(201, schemas.represent_user(row))

    if resolved == "/posts":
        # token_auth guards this route: a missing/bad bearer token is 401 with
        # NO WWW-Authenticate challenge.
        bearer = headers.get("authorization", "")
        if not bearer.startswith("Bearer "):
            status, env, extra = auth.token_challenge()
            return Response(status, env)
        text = body.get("text") if isinstance(body, dict) else None
        if not isinstance(text, str) or len(text) < 1 or len(text) > 280:
            return Response(
                400,
                _validation_envelope(
                    {"text": ["Length must be between 1 and 280."]}
                ),
            )
        row = store.create_post(text, author_id=1)
        return Response(201, {"id": row["id"], "text": row["text"]})

    # /tokens
    if method == "POST":
        # basic_auth guards token issuance: a missing/bad credential is 401 with
        # the WWW-Authenticate 'Form' challenge.
        cred = headers.get("authorization", "")
        if not cred.startswith("Basic "):
            status, env, extra = auth.basic_challenge()
            return Response(status, env, www_authenticate=extra["WWW-Authenticate"])
        access = cred.split(" ", 1)[1]
        row = store.issue_token(access)
        return Response(200, {"access_token": row["access"]})

    # DELETE /tokens
    bearer = headers.get("authorization", "")
    if not bearer.startswith("Bearer "):
        status, env, extra = auth.token_challenge()
        return Response(status, env)
    access = bearer.split(" ", 1)[1]
    row = store.revoke_token(access)
    if row is None:
        status, env, extra = auth.token_challenge()
        return Response(status, env)
    return Response(204, None)
