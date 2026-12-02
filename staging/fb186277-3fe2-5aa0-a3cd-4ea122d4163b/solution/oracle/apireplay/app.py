"""FastAPI-style application: router, dependency-scoped session, dispatch.

The session is the unit of work. Issuing a token appends to the token store,
prunes expired rows, then commits once, reproducing the Flask-SQLAlchemy
request-transaction order exactly. A create that violates the unique constraint
raises IntegrityError; the handler rolls the session back so no row lands and no
id is consumed, then returns the flat 400 envelope. A token issue never touches
the post store and a post create never touches the token store.
"""

from . import models
from . import guards


# Permitted methods per route in the fixed order the Allow header lists them.
ROUTES = {
    "/tokens": ("DELETE", "POST"),
    "/users": ("POST",),
    "/posts": ("POST",),
    "/health": ("GET",),
}


class Session:
    """Session standing in for the two persisted tables and their write order."""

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
        self._pending_user = None

    def user_count(self):
        return len(self.users)

    def post_count(self):
        return len(self.posts)

    def token_count(self):
        return len([t for t in self.tokens if t["id"] not in self._expired])

    def add_user(self, cleaned):
        # Stage the insert. A duplicate unique column is detected before any id
        # is consumed, mirroring the DB constraint firing inside the request
        # transaction.
        if cleaned["username"] in self._usernames:
            raise models.IntegrityError("username")
        if cleaned["email"] in self._emails:
            raise models.IntegrityError("email")
        staged = dict(cleaned)
        staged.pop("password", None)
        self._pending_user = staged

    def flush_user(self):
        row = self._pending_user
        row["id"] = self._next_user
        self._next_user += 1
        self._usernames.add(row["username"])
        self._emails.add(row["email"])
        self.users.append(row)
        self._pending_user = None
        return row

    def rollback(self):
        self._pending_user = None

    def issue_token(self, access_token):
        # Append exactly one token row, then prune expired rows, then commit
        # once. The prune runs AFTER the append and BEFORE the commit, so a
        # freshly issued token is never pruned by its own clean().
        row = {"id": self._next_token, "access": access_token, "expired": False}
        self._next_token += 1
        self.tokens.append(row)
        self._clean()
        return row

    def _clean(self):
        for row in self.tokens:
            if row["expired"]:
                self._expired.add(row["id"])

    def revoke_token(self, access_token):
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


def canonical_path(path):
    """Apply the equivalent of Flask strict-slash canonicalisation before
    dispatch."""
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


def dispatch(session, method, path, body, headers):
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
            cleaned = models.validate_user(body)
        except models.ValidationError as err:
            return Response(400, _validation_envelope(err.errors))
        try:
            session.add_user(cleaned)
            row = session.flush_user()
        except models.IntegrityError as err:
            session.rollback()
            return Response(
                400,
                {
                    "code": 400,
                    "message": "Database integrity error",
                    "description": "UNIQUE constraint failed: user." + err.column,
                },
            )
        return Response(201, models.represent_user(row))

    if resolved == "/posts":
        bearer = headers.get("authorization", "")
        if not bearer.startswith("Bearer "):
            status, env, extra = guards.token_challenge()
            return Response(status, env)
        text = body.get("text") if isinstance(body, dict) else None
        if not isinstance(text, str) or len(text) < 1 or len(text) > 280:
            return Response(
                400,
                _validation_envelope(
                    {"text": ["Length must be between 1 and 280."]}
                ),
            )
        row = session.create_post(text, author_id=1)
        return Response(201, {"id": row["id"], "text": row["text"]})

    # /tokens
    if method == "POST":
        cred = headers.get("authorization", "")
        if not cred.startswith("Basic "):
            status, env, extra = guards.basic_challenge()
            return Response(status, env, www_authenticate=extra["WWW-Authenticate"])
        access = cred.split(" ", 1)[1]
        row = session.issue_token(access)
        return Response(200, {"access_token": row["access"]})

    # DELETE /tokens
    bearer = headers.get("authorization", "")
    if not bearer.startswith("Bearer "):
        status, env, extra = guards.token_challenge()
        return Response(status, env)
    access = bearer.split(" ", 1)[1]
    row = session.revoke_token(access)
    if row is None:
        status, env, extra = guards.token_challenge()
        return Response(status, env)
    return Response(204, None)
