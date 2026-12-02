"""The DRF view layer: routing, method dispatch, persistence and transactions.

The in-process store stands in for the Django ORM table. The create path is
wrapped in an atomic() boundary: a duplicate unique title raises IntegrityError,
DRF maps it to a flat 400 envelope, and the transaction rolls back so the row
count does not advance.
"""

from . import serializers

# Permitted methods per route, in the fixed order DRF lists them in the Allow
# header of a 405 response.
ROUTES = {
    "/items/": ("GET", "POST"),
    "/items/count/": ("GET",),
}


class Store:
    """In-process stand-in for the persisted table."""

    def __init__(self):
        self.rows = []
        self._next_id = 1
        self._titles = set()

    def count(self):
        return len(self.rows)

    def create(self, cleaned):
        # Emulates the UNIQUE(title) constraint inside an atomic() block. On a
        # collision the insert is rolled back: no id is consumed and no row is
        # appended, so the persisted count is unchanged.
        if cleaned["title"] in self._titles:
            raise IntegrityError("title")
        row = dict(cleaned)
        row["id"] = self._next_id
        self._next_id += 1
        self._titles.add(cleaned["title"])
        self.rows.append(row)
        return row

    def list(self):
        return [serializers.represent(row) for row in self.rows]


class IntegrityError(Exception):
    def __init__(self, field):
        super().__init__("integrity error")
        self.field = field


def canonical_path(path):
    """Apply Django APPEND_SLASH: a path without a trailing slash that matches a
    known route once a slash is appended resolves to that route."""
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


def dispatch(store, method, path, body):
    """Resolve one request to a Response, mirroring DRF's status contract."""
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
        return Response(200, {"count": store.count()})

    if method == "GET":
        return Response(200, store.list())

    # POST /items/
    try:
        cleaned = serializers.validate_create(body)
    except serializers.ValidationError as err:
        return Response(400, err.errors)

    try:
        row = store.create(cleaned)
    except IntegrityError:
        return Response(400, {"title": ["record with this title already exists."]})

    return Response(201, serializers.represent(row))
