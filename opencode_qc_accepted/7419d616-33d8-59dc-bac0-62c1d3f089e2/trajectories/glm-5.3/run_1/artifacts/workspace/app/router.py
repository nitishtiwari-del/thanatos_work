"""The URL resolution: route tables resolved in declaration order.

The routes are mounted under the literal prefixes the retired stack used, the
format suffixes exist only where the retired router generated them, and the
verbs a route answers with are the actions its viewset implements. The
patterns the not-found page lists are the same ones the retired stack printed,
so the page it renders is byte for byte the one it rendered.
"""

from __future__ import annotations

import re
from functools import wraps

from app import exceptions, views

CONVERTERS = {
    'str': r'[^/]+',
    'uuid': r'[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-'
            r'[0-9a-fA-F]{4}-[0-9a-fA-F]{12}',
    'int': r'[0-9]+',
    'drf_format_suffix': r'\.[a-z0-9]+/?',
}

FORMAT_SUFFIX = r'\.(?P<format>[a-z0-9]+)/?$'
LOOKUP = r'[^/.]+'
SUFFIX_ROUTE = '<drf_format_suffix:format>'


def compile_pattern(pattern: str):
    """Compile a route template into an anchored regular expression."""
    regex = ''
    position = 0
    for match in re.finditer(r'<(?:([a-zA-Z_]+):)?([a-zA-Z_][a-zA-Z0-9_]*)>',
                             pattern):
        regex += re.escape(pattern[position:match.start()])
        converter, name = match.group(1) or 'str', match.group(2)
        regex += '(?P<%s>%s)' % (name, CONVERTERS.get(converter, converter))
        position = match.end()
    regex += re.escape(pattern[position:])
    return re.compile('^' + regex + '$')


def get_default_basename(viewset) -> str:
    """The basename a viewset's own model names, as the router derived it."""
    model = getattr(viewset, 'queryset', None)
    if model is None:
        raise exceptions.ImproperlyConfigured(
            '`basename` argument not specified, and could not determine the '
            'default name from the viewset, as it does not have a queryset.'
        )
    return model.__name__.lower()


def _escape_prefix(prefix: str) -> str:
    """The prefix as the router wrote it into its own route patterns."""
    return re.escape(prefix).replace(r'\-', '-')


class Route:
    """One URL pattern, bound to the handler it resolves to.

    A pattern is either a route template, its converters written as
    ``<type:name>``, or a pattern the router generated, an anchored regular
    expression carried whole.
    """

    def __init__(self, pattern: str, view, name: str = None,
                 describe: str = None, generated: bool = False):
        self.pattern = pattern
        self.view = view
        self.name = name
        self.describe = pattern if describe is None else describe
        self.regex = (
            re.compile(pattern) if generated else compile_pattern(pattern))

    def match(self, path: str):
        """The arguments the path carries, when it resolves here."""
        match = self.regex.match(path)
        return match.groupdict() if match else None


class Include:
    """Another route table mounted under a literal prefix."""

    def __init__(self, prefix: str, table, name: str = None):
        self.prefix = prefix
        self.table = table
        self.name = name
        self.describe = prefix

    def match(self, path: str):
        """The table's resolution, when the prefix the path carries is ours."""
        if not path.startswith(self.prefix):
            return None
        return self.table.match(path[len(self.prefix):])

    def tried(self, path: str) -> list:
        """The patterns this table contributes, its own prefix named first.

        A path the prefix does not carry lists the prefix alone; one it does
        carries lists the table's patterns, the prefix named before each. A
        mounted table carries no name of its own, so the page prints none.
        """
        if not path.startswith(self.prefix):
            return [[(self.describe, None)]]
        return [
            [(self.describe, None)] + inner
            for inner in self.table.tried(path[len(self.prefix):])
        ]


class Router:
    """The route table, resolved in the order the routes were declared."""

    def __init__(self):
        self.mounted: list = []
        self.registry: list = []
        self.api_root_dict: dict = {}

    # -- declaration --------------------------------------------------------

    def route(self, pattern: str, view, name: str = None) -> None:
        """Bind a plain pattern to the handler it resolves to."""
        if isinstance(view, type):
            view = view.as_view()
        self.mounted.append(Route(pattern, view, name))

    def include(self, prefix: str, table, name: str = None) -> None:
        """Mount another table under a literal prefix."""
        self.mounted.append(Include(prefix, table, name))

    def register(self, prefix: str, viewset, basename: str = None) -> None:
        """Bind a viewset's collection, detail and extra action routes."""
        self.registry.append(
            (prefix, viewset, basename or get_default_basename(viewset))
        )
        self.api_root_dict[prefix] = viewset

    # -- the router generated routes ---------------------------------------

    def get_urls(self) -> list:
        """The routes of every registered viewset, then the root view."""
        routes = []
        for prefix, viewset, basename in self.registry:
            routes.extend(self.viewset_routes(prefix, viewset, basename))
        if self.registry:
            root = Route('', self.root_view(), 'api-root')
            routes.extend([root, self.suffix_route(root)])
        return self.mounted + routes

    @staticmethod
    def suffix_route(route: Route) -> Route:
        """A route's format suffix twin, the way the router built them."""
        return Route(
            SUFFIX_ROUTE, route.view, route.name, describe=SUFFIX_ROUTE)

    def viewset_routes(self, prefix: str, viewset, basename: str) -> list:
        """The collection, extra action and detail routes of a viewset.

        The routes sit in the order the retired router generated them: the
        collection, then the extra actions it declared, then the detail route,
        each with its format suffix twin beside it, and the trailing slash the
        router kept.
        """
        routes = []

        list_actions = self.method_map(
            viewset, {'get': 'list', 'post': 'create'})
        detail_actions = self.method_map(
            viewset,
            {'get': 'retrieve', 'put': 'update', 'patch': 'partial_update',
             'delete': 'destroy'},
        )

        if list_actions:
            routes.extend(self.suffixed_pair(
                r'^%s/$' % _escape_prefix(prefix),
                as_view(viewset, list_actions, 'List'),
                '%s-list' % basename,
            ))

        for extra in viewset.get_extra_actions():
            if extra.detail:
                continue
            actions = {method: extra.__name__ for method in extra.mapping}
            routes.extend(self.suffixed_pair(
                r'^%s/%s/$' % (_escape_prefix(prefix), extra.url_path),
                as_view(viewset, actions, extra.url_name),
                '%s-%s' % (basename, extra.url_name),
            ))

        if detail_actions:
            routes.extend(self.suffixed_pair(
                r'^%s/(?P<pk>%s)/$' % (_escape_prefix(prefix), LOOKUP),
                as_view(viewset, detail_actions, 'Instance'),
                '%s-detail' % basename,
            ))

            for extra in viewset.get_extra_actions():
                if not extra.detail:
                    continue
                actions = {method: extra.__name__ for method in extra.mapping}
                routes.extend(self.suffixed_pair(
                    r'^%s/(?P<pk>%s)/%s/$' % (_escape_prefix(prefix), LOOKUP,
                                              extra.url_path),
                    as_view(viewset, actions, extra.url_name),
                    '%s-%s' % (basename, extra.url_name),
                ))

        return routes

    @staticmethod
    def suffixed_pair(regex: str, view, name: str) -> list:
        """A route and its format suffix twin, the way the router built
        them."""
        stripped = regex.rstrip('$').rstrip('/')
        return [Route(regex, view, name, generated=True),
                Route(stripped + FORMAT_SUFFIX, view, name,
                      describe=stripped + FORMAT_SUFFIX, generated=True)]

    def method_map(self, viewset, mapping: dict) -> dict:
        """The verbs the viewset implements, of the verbs the route offers."""
        return {
            method: action_name
            for method, action_name in mapping.items()
            if hasattr(viewset, action_name)
        }

    def root_view(self):
        """The default basic root view the router generated."""

        class APIRootView(views.View):
            """The default basic root view for DefaultRouter"""

            permission_classes = ()

            def get(self, request, **kwargs):
                from app import wire

                base = request.path.rstrip('/')
                return wire.json_response({
                    prefix: request.build_absolute_uri(
                        '%s/%s/' % (base, prefix))
                    for prefix in self.api_root_dict
                })

        APIRootView.api_root_dict = dict(self.api_root_dict)
        return as_view(APIRootView, {'get': 'get'}, None)

    # -- resolution --------------------------------------------------------

    def build(self) -> list:
        if not hasattr(self, '_routes'):
            self._routes = self.get_urls()
        return self._routes

    def resolve(self, path: str):
        """The view and the arguments the path resolves to."""
        for mounted in self.build():
            if isinstance(mounted, Include):
                if path.startswith(mounted.prefix):
                    view, kwargs = mounted.table.resolve(
                        path[len(mounted.prefix):])
                    if view is not None:
                        return view, kwargs
            elif mounted.match(path) is not None:
                return mounted.view, mounted.match(path)
        return None, None

    def is_valid_path(self, path: str) -> bool:
        """True when the path resolves against this table."""
        view, _ = self.resolve(path)
        return view is not None

    # -- the patterns a failed resolution lists ----------------------------

    def tried(self, path: str) -> list:
        """The patterns the path was tried against, in the order tried.

        A pattern that matched nothing is listed on its own; a mounted table
        lists its own patterns, its prefix named before each.
        """
        entries = []
        for mounted in self.build():
            if isinstance(mounted, Include):
                entries.extend(mounted.tried(path))
            elif mounted.match(path) is None:
                entries.append([(mounted.describe, mounted.name)])
        return entries


class ViewSet(views.View):
    """A route handler whose verbs map onto the actions it implements."""

    http_method_names = ('get', 'post', 'put', 'patch', 'delete', 'head',
                         'options')

    def __init__(self, actions: dict = None, suffix: str = None, **kwargs):
        super().__init__(**kwargs)
        self.action_map = dict(actions or {})
        for method, action_name in self.action_map.items():
            setattr(self, method, getattr(self, action_name))
        self.suffix = suffix

    @classmethod
    def get_extra_actions(cls) -> list:
        """The actions the viewset declares on routes of their own.

        The actions are listed by attribute name, the way the retired stack
        collected them, so the routes they bind sit in that order.
        """
        return [
            getattr(cls, name) for name in dir(cls)
            if hasattr(getattr(cls, name), 'mapping')
        ]

    def initialize_request(self, request, **kwargs):
        """Name the action the request resolves to, as the router bound it."""
        request = super().initialize_request(request, **kwargs)

        method = request.method.lower()
        if method == 'options':
            # The base view always handles OPTIONS, so the action is the
            # metadata document it answers with.
            self.action = 'metadata'
        else:
            self.action = self.action_map.get(method)
        return request


def action(methods, detail=False, url_path=None, name=None):
    """Declare an extra action a viewset carries on its own route."""
    methods = [method.lower() for method in methods]

    def decorator(func):
        func.mapping = methods
        func.detail = detail
        func.url_path = url_path or func.__name__
        func.url_name = name or func.__name__.replace('_', '-')
        return wraps(func)(func)

    return decorator


def as_view(view_class, actions: dict = None, suffix: str = None):
    """Bind a viewset's actions, the way the retired router did."""
    actions = dict(actions or {})
    if 'get' in actions and 'head' not in actions:
        actions['head'] = actions['get']

    def view(request, **kwargs):
        instance = view_class(actions=actions, suffix=suffix)
        return instance.dispatch(request, **kwargs)

    return view
