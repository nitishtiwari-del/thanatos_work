"""Resolving the names of the routes of the API.

The registry is filled by :mod:`app.urls` when the application is created, and
``reverse`` also answers outside a request, so a test module may resolve the
names it addresses the API by at import time.
"""
from urllib.parse import quote

#: The registered routes, keyed by the names they are addressed by.
ROUTES = {}

_LOADED = False


class Route:
    """A single route of the API."""

    def __init__(self, name, rule, endpoint=None, methods=None, view=None,
                 namespace=None, aliases=None):
        self.name = name
        self.rule = rule
        self.endpoint = endpoint
        self.methods = methods
        self.view = view
        self.aliases = list(aliases or [])
        self.namespace = namespace

    def parameters(self):
        """Return the names of the parameters of the route."""
        names = []
        for part in self.rule.split('/'):
            if not part.startswith('<'):
                continue
            inner = part[1:-1]
            names.append(inner.split(':', 1)[-1])
        return names

    def bind(self, args=None, kwargs=None):
        """Return the path of the route with its parameters filled in."""
        values = dict(kwargs or {})
        if args:
            for name, value in zip(self.parameters(), args):
                values.setdefault(name, value)

        parts = []
        for part in self.rule.split('/'):
            if not part.startswith('<'):
                parts.append(part)
                continue
            inner = part[1:-1]
            name = inner.split(':', 1)[-1]
            if name not in values:
                raise ValueError('No value for the parameter {!r} of {!r}'.format(
                    name, self.name))
            parts.append(quote(str(values[name]), safe=''))
        return '/'.join(parts)

    def __repr__(self):
        return '<Route {} {}>'.format(self.name, self.rule)


def register_route(route):
    """Add a route to the registry, under every name it is addressed by."""
    for name in [route.name] + route.aliases:
        ROUTES[name] = route


def _ensure_loaded():
    """Fill the registry the first time a route is resolved.

    The routes of the project are resolved before its application is created,
    so a test module may name the routes it addresses at import time.
    """
    global _LOADED
    if _LOADED:
        return

    if not ROUTES:
        from app.urls import register_names

        register_names()
    _LOADED = True


def _lookup(viewname):
    """Return the route a view name addresses."""
    _ensure_loaded()
    route = ROUTES.get(viewname)
    if route is not None:
        return route

    # A dotted endpoint names the same route a colon separated name does.
    for name in (viewname, viewname.replace('.', ':'), viewname.replace(':', '.')):
        route = ROUTES.get(name)
        if route is not None:
            return route

    # An endpoint is also addressed by the name of its view set.
    for route in ROUTES.values():
        if route.endpoint == viewname:
            return route
    return None


def reverse(viewname, args=None, kwargs=None, **extra):
    """Return the URL a route name, with its arguments, resolves to.

    The name may name a route with colon separated namespaces, or with the
    dotted endpoint a view is registered under.
    """
    route = _lookup(viewname)
    if route is None:
        raise ValueError('Reverse for {!r} not found'.format(viewname))

    path = route.bind(args, kwargs)

    request = extra.pop('request', None)
    scheme = extra.pop('scheme', None)
    host = extra.pop('host', None)
    fmt = extra.pop('format', None)
    extra.pop('urlconf', None)

    if fmt and not path.endswith('.{}'.format(fmt)):
        path = '{}.{}'.format(path, fmt)

    if extra:
        # The remaining keywords are parameters of the route.
        path = route.bind(args, {**(kwargs or {}), **extra})

    if request is None and scheme is None and host is None:
        return path

    if request is not None:
        return request.host_url.rstrip('/') + path

    return '{}://{}{}'.format(scheme or 'http', host or 'testserver', path)


def get_routes():
    """Return every registered route."""
    _ensure_loaded()
    return list(ROUTES.values())
