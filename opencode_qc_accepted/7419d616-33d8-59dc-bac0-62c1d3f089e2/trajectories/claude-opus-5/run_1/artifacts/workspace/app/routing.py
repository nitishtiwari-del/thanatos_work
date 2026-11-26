"""Matching a request to the route that answers it.

A path is declared the way the retired stack declared one, and a collection
served under ``/api/recipe`` or ``/api/user/admin`` also answers under a
``.json`` or ``.api`` suffix.
"""

import re
import uuid
from typing import Any, Callable, Mapping, Sequence

from starlette.routing import BaseRoute, Match, Mount
from starlette.routing import Router as RouteTable

from app.middleware import not_found


PARAM_RE = re.compile(r'<(?P<type>[a-z]+):(?P<name>[a-z_0-9]+)>')

#: What each kind of path parameter matches.
PARAM_PATTERNS = {
    'str': r'[^/]+',
    'int': r'[0-9]+',
    'pk': r'[^/.]+',
    'uuid': r'[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}',
}

#: How the value of a path parameter reaches the handler.
CONVERTERS: dict[str, Callable[[str], Any]] = {
    'int': int,
    'uuid': uuid.UUID,
}

FORMAT_SUFFIX = r'\.(?P<format>[a-z0-9]+)/?$'

#: How a detail path names the row it is about.
LOOKUP = '<pk:pk>'


def route_path(scope: Mapping[str, Any]) -> str:
    """The part of the path of a request a mounted route is matched on."""
    path: str = scope['path']
    root_path = scope.get('root_path', '')
    if not root_path or not path.startswith(root_path):
        return path
    if path == root_path:
        return ''
    if path[len(root_path)] == '/':
        return path[len(root_path):]
    return path


def compile_path(path: str) -> tuple[str, dict[str, Callable]]:
    """Turn a declared path into the expression that matches it."""
    pattern = ''
    converters: dict[str, Callable] = {}
    index = 0
    for match in PARAM_RE.finditer(path):
        pattern += re.escape(path[index:match.start()])
        kind, name = match.group('type'), match.group('name')
        pattern += '(?P<{}>{})'.format(name, PARAM_PATTERNS[kind])
        if kind in CONVERTERS:
            converters[name] = CONVERTERS[kind]
        index = match.end()
    pattern += re.escape(path[index:])
    return '^{}$'.format(pattern), converters


def with_format_suffix(pattern: str) -> str:
    """Return the expression that also matches a format suffix."""
    return pattern.rstrip('$').rstrip('/') + FORMAT_SUFFIX


class ApiRoute(BaseRoute):
    """One path the project answers."""

    def __init__(self, pattern: str, app: Any, name: str | None = None,
                 converters: Mapping[str, Callable] | None = None):
        self.pattern = pattern
        self.regex = re.compile(pattern)
        self.app = app
        self.name = name
        self.converters = dict(converters or {})

    def matches(self, scope: Mapping[str, Any]) -> tuple[Match, dict]:
        match = self.regex.match(route_path(scope))
        if match is None:
            return Match.NONE, {}
        path_params = dict(scope.get('path_params', {}))
        for name, value in match.groupdict().items():
            if value is None:
                continue
            converter = self.converters.get(name)
            path_params[name] = converter(value) if converter else value
        return Match.FULL, {'path_params': path_params,
                            'endpoint': self.app}

    async def handle(self, scope: Mapping[str, Any], receive: Any,
                     send: Any) -> None:
        await self.app(scope, receive, send)


def include(prefix: str, routes: Sequence[BaseRoute]) -> Mount:
    """Serve a set of routes under a literal prefix."""
    return Mount(prefix, app=RouteTable(routes=list(routes),
                                        redirect_slashes=False,
                                        default=not_found))


def path(declared: str, view: Any, name: str | None = None,
         **initkwargs: Any) -> ApiRoute:
    """Declare the route a view answers."""
    pattern, converters = compile_path(declared)
    return ApiRoute(pattern, view.as_asgi(**initkwargs), name=name,
                    converters=converters)


class Router:
    """Builds the routes of the view sets it is handed.

    A view set answers a collection, a detail path and whatever action it
    marks as a route of its own; each of those also answers under a format
    suffix, and the index names them all.
    """

    list_mapping = (('get', 'list'), ('post', 'create'))
    detail_mapping = (('get', 'retrieve'), ('put', 'update'),
                      ('patch', 'partial_update'), ('delete', 'destroy'))

    def __init__(self, root_view: Any):
        self.root_view = root_view
        self.registry: list[tuple[str, Any, str]] = []

    def register(self, prefix: str, viewset: Any,
                 basename: str | None = None) -> None:
        """Serve a view set under ``prefix``."""
        self.registry.append(
            (prefix, viewset, basename or prefix.replace('/', '-')))

    def method_map(self, viewset: Any,
                   mapping: Sequence[tuple[str, str]]) -> dict[str, str]:
        """Keep the methods a view set has a handler for."""
        return {method: action for method, action in mapping
                if hasattr(viewset, action)}

    def dynamic_actions(self, viewset: Any, detail: bool) -> list[Any]:
        """The methods a view set marks as routes of their own."""
        found = []
        for name in dir(viewset):
            handler = getattr(viewset, name, None)
            if getattr(handler, 'detail', None) is detail:
                found.append(handler)
        return found

    @property
    def routes(self) -> list[BaseRoute]:
        """Every route this router serves."""
        routes: list[BaseRoute] = []
        index: dict[str, str] = {}

        for prefix, viewset, basename in self.registry:
            index[prefix] = f'{prefix}/'
            routes += self.viewset_routes(prefix, viewset, basename)

        routes.insert(0, path('/', self.root_view, name='api-root',
                              api_root_dict=index))
        return routes

    def viewset_routes(self, prefix: str, viewset: Any,
                       basename: str) -> list[BaseRoute]:
        """The routes one view set answers."""
        routes: list[BaseRoute] = []

        collection = self.method_map(viewset, self.list_mapping)
        if collection:
            routes += self.route(f'/{prefix}/', viewset, collection,
                                 f'{basename}-list')

        for handler in self.dynamic_actions(viewset, detail=False):
            mapping = {method: handler.__name__
                       for method in handler.bind_to_methods}
            routes += self.route(f'/{prefix}/{handler.url_path}/', viewset,
                                 mapping, f'{basename}-{handler.url_path}')

        detail = self.method_map(viewset, self.detail_mapping)
        if detail:
            routes += self.route(f'/{prefix}/{LOOKUP}/', viewset, detail,
                                 f'{basename}-detail')

        for handler in self.dynamic_actions(viewset, detail=True):
            mapping = {method: handler.__name__
                       for method in handler.bind_to_methods}
            routes += self.route(
                f'/{prefix}/{LOOKUP}/{handler.url_path}/', viewset,
                mapping,
                f'{basename}-{handler.url_path}')

        return routes

    def route(self, declared: str, viewset: Any, mapping: Mapping[str, str],
              name: str) -> list[BaseRoute]:
        """A route and the same route under a format suffix."""
        pattern, converters = compile_path(declared)
        app = viewset.as_asgi(actions=dict(mapping))
        return [
            ApiRoute(pattern, app, name=name, converters=converters),
            ApiRoute(with_format_suffix(pattern), app,
                     name=f'{name}-format', converters=converters),
        ]


def path_resolves(routes: Sequence[BaseRoute], candidate: str) -> bool:
    """Say whether a path reaches a route."""
    scope = {'type': 'http', 'method': 'GET', 'path': candidate,
             'root_path': ''}
    return _resolves(routes, scope)


def _resolves(routes: Sequence[BaseRoute], scope: Mapping[str, Any]) -> bool:
    for route in routes:
        match, child_scope = route.matches(scope)
        if match is Match.NONE:
            continue
        if isinstance(route, Mount):
            if _resolves(route.routes, {**scope, **child_scope}):
                return True
            continue
        return True
    return False
