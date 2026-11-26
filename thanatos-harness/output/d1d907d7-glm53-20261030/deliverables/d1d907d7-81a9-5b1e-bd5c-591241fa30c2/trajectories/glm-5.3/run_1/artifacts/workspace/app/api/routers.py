"""The routers that map the view sets of the API onto its routes."""
#: One route of a view set: its rule, the methods it accepts and its name.
class Route:
    def __init__(self, rule, mapping, name, detail, initkwargs=None):
        self.rule = rule
        self.mapping = mapping
        self.name = name
        self.detail = detail
        self.initkwargs = initkwargs or {}


class DynamicRoute:
    def __init__(self, rule, name, detail, initkwargs=None):
        self.rule = rule
        self.name = name
        self.detail = detail
        self.initkwargs = initkwargs or {}


def join(prefix, rule):
    """Return the rule of a route, under the prefix the router is mounted at."""
    parts = [part for part in (prefix.strip('/'), rule.strip('/')) if part]
    return '{}/'.format('/'.join(parts)) if parts else '/'


class BaseRouter:
    """Maps the view sets of the API onto the routes they answer on."""

    def __init__(self, namespace=None, prefix=''):
        self.registry = []
        self.namespace = namespace
        self.prefix = prefix
        self._routes = None

    def register(self, prefix, viewset, basename=None):
        """Register a view set under a prefix of the API."""
        if basename is None:
            basename = self.get_default_basename(viewset)
        self.registry.append((prefix, viewset, basename))
        self._routes = None

    def get_default_basename(self, viewset):
        """Return the name a view set is registered under."""
        model = getattr(viewset, 'model', None) or getattr(viewset, 'queryset', None)
        if model is None:
            raise ValueError('Register the view set with a basename.')
        return getattr(model, 'model', model).__name__.lower()

    def get_lookup(self, viewset):
        """Return the parameter the detail route reads its row with."""
        lookup = getattr(viewset, 'lookup_field', 'pk')
        lookup_url = getattr(viewset, 'lookup_url_kwarg', None) or lookup
        return '<string:{}>'.format(lookup_url)

    def get_routes(self, viewset):
        """Return the routes of a view set, its actions included."""
        routes = []
        for route in self.routes:
            if isinstance(route, DynamicRoute):
                for method in viewset.get_extra_actions():
                    if method.detail != route.detail:
                        continue
                    mapping = {name: method.__name__ for name in method.methods}
                    routes.append(Route(
                        route.rule.replace('{url_path}', method.url_path),
                        mapping,
                        route.name.replace('{url_name}', method.url_name),
                        route.detail, method.kwargs))
                continue
            routes.append(route)
        return routes

    def get_method_map(self, viewset, mapping):
        """Return the actions of a mapping a view set really answers."""
        return {method: action for method, action in mapping.items()
                if hasattr(viewset, action)}

    def get_urls(self, prefix=''):
        """Return the routes every registered view set answers on."""
        routes = []

        for viewset_prefix, viewset, basename in self.registry:
            lookup = self.get_lookup(viewset)
            for route in self.get_routes(viewset):
                mapping = self.get_method_map(viewset, route.mapping)
                if not mapping:
                    continue

                rule = route.rule.format(
                    prefix=viewset_prefix, lookup=lookup, trailing_slash='/')
                name = route.name.format(basename=basename)

                initkwargs = dict(route.initkwargs)
                initkwargs['basename'] = basename
                initkwargs['detail'] = route.detail

                view = viewset.as_view(mapping, **initkwargs)
                routes.append(_Route(
                    join(prefix, rule),
                    view, name, mapping, viewset, self.namespace, basename))
        return routes

    @property
    def urls(self):
        """Return the routes of the router."""
        if self._routes is None:
            self._routes = self.get_urls()
        return self._routes


class _Route:
    """A route the router hands to the application."""

    def __init__(self, rule, view, name, methods, viewset, namespace, basename,
                 endpoint=None):
        self.rule = rule
        self.view = view
        self.name = name
        self.methods = methods
        self.viewset = viewset
        self.namespace = namespace
        self.basename = basename
        self.endpoint = endpoint or '{}.{}'.format(namespace or 'api', name)

    @property
    def full_name(self):
        """Return the name the route is addressed by."""
        if self.namespace:
            return '{}:{}'.format(self.namespace, self.name)
        return self.name


class SimpleRouter(BaseRouter):
    """Maps a view set onto a list and a detail route."""

    routes = [
        Route(
            '{prefix}{trailing_slash}',
            {'get': 'list', 'post': 'create'},
            '{basename}-list', False,
            {'suffix': 'List'}),
        DynamicRoute(
            '{prefix}/{url_path}{trailing_slash}', '{basename}-{url_name}',
            False, {}),
        Route(
            '{prefix}/{lookup}{trailing_slash}',
            {'get': 'retrieve', 'put': 'update', 'patch': 'partial_update',
             'delete': 'destroy'},
            '{basename}-detail', True,
            {'suffix': 'Instance'}),
        DynamicRoute(
            '{prefix}/{lookup}/{url_path}{trailing_slash}',
            '{basename}-{url_name}', True, {}),
    ]


class DefaultRouter(SimpleRouter):
    """Maps the view sets of the API onto routes, and onto an API root."""

    root_view_name = 'api-root'

    def __init__(self, namespace=None, prefix=''):
        super().__init__(namespace)
        self.prefix = prefix

    def get_urls(self, prefix=''):
        """Return the routes of the router, the root document included."""
        prefix = self.prefix or prefix
        routes = super().get_urls(prefix=prefix)
        routes.append(self._root_route(prefix))
        return routes

    def _root_route(self, prefix=''):
        """Return the route that answers with the document of the API."""
        from app.api.views import APIRootView

        view = APIRootView.as_view(
            api_root_dict={name: '{}-list'.format(basename)
                           for name, _viewset, basename in self.registry},
            namespace=self.namespace,
        )
        return _Route(
            join(prefix, ''), view, self.root_view_name, {'get'}, None,
            self.namespace, 'api-root',
            endpoint='{}:{}'.format(self.namespace or 'api',
                                    self.root_view_name))
