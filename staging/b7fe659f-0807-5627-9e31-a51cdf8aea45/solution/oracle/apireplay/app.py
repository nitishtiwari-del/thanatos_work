"""FastAPI-style application: router, dependency-scoped session, dispatch.

The session is the unit of work. A create that violates the unique constraint
raises IntegrityError; the handler rolls the session back so no row lands and no
id is consumed, then returns the DRF-shaped 400 envelope. This reproduces the
Django atomic() request-transaction rollback exactly.
"""

from . import models

# Permitted methods per route in the fixed order the Allow header lists them.
ROUTES = {
    "/items/": ("GET", "POST"),
    "/items/count/": ("GET",),
}


class Session:
    """SQLAlchemy-style session standing in for the persisted table."""

    def __init__(self):
        self.rows = []
        self._next_id = 1
        self._titles = set()
        self._pending = None

    def count(self):
        return len(self.rows)

    def add(self, cleaned):
        # Stage the insert. A duplicate unique title is detected at flush, before
        # any id is consumed, mirroring the DB constraint firing inside atomic().
        if cleaned["title"] in self._titles:
            raise models.IntegrityError("title")
        self._pending = dict(cleaned)

    def flush(self):
        row = self._pending
        row["id"] = self._next_id
        self._next_id += 1
        self._titles.add(row["title"])
        self.rows.append(row)
        self._pending = None
        return row

    def rollback(self):
        # Discard the staged insert; the session returns to its prior state.
        self._pending = None

    def list(self):
        return [models.represent(row) for row in self.rows]


def canonical_path(path):
    """Apply the equivalent of Django APPEND_SLASH before dispatch."""
    if path in ROUTES:
        return path
    if not path.endswith("/") and (path + "/") in ROUTES:
        return path + "/"
    return path


class Response:
    def __init__(self, status, body, allow=None):
        self.status = status
        self.body = body
        self.allow = allow


def dispatch(session, method, path, body):
    resolved = canonical_path(path)
    if resolved not in ROUTES:
        return Response(404, {"detail": "Not found."})

    allowed = ROUTES[resolved]
    if method not in allowed:
        return Response(
            405,
            {"detail": 'Method "' + method + '" not allowed.'},
            allow=", ".join(allowed),
        )

    if resolved == "/items/count/":
        return Response(200, {"count": session.count()})

    if method == "GET":
        return Response(200, session.list())

    # POST /items/
    try:
        cleaned = models.validate_create(body)
    except models.ValidationError as err:
        return Response(400, err.errors)

    try:
        session.add(cleaned)
        row = session.flush()
    except models.IntegrityError:
        session.rollback()
        return Response(400, {"title": ["record with this title already exists."]})

    return Response(201, models.represent(row))
