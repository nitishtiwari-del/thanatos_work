"""The routes of the API, built from the routers of the project."""
import core.urls as urls
from werkzeug.routing import BaseConverter

#: The methods a route of the API accepts. The view answers the ones it knows,
#: so an anonymous request answers 401 before an unimplemented one answers 405.
API_METHODS = ('GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS')

#: The routes of the API always end in a slash, the redirect to it is answered
#: by the application itself.
TRAILING_SLASH = False


class FormatConverter(BaseConverter):
    """The format a route of the API ends with, ``json`` for instance."""

    regex = '[a-zA-Z0-9]+'


class SimpleRoute:
    """A route a plain view answers on."""

    def __init__(self, name, rule, view, methods):
        self.name = name
        self.rule = rule
        self.view = view
        self.methods = methods
        self.full_name = name


def all_routes():
    """Return every route the API answers on."""
    from recipe.urls import router as recipe_router
    from user.admin.urls import router as admin_router
    from user.urls import list_routes

    routes = []
    routes.extend(recipe_router.get_urls(prefix='api/recipe'))
    routes.extend(admin_router.get_urls(prefix='api/user/admin'))
    for route in list_routes():
        routes.append(SimpleRoute(route.name, route.rule, route.view,
                                  route.methods))
    return routes


def register_names():
    """Add the names of the routes of the API to the registry of the names."""
    for route in all_routes():
        aliases = [route.full_name.replace(':', '.')]
        # The dotted path of a view names the route it answers, as long as the
        # route does not name one of the rows of the view.
        view = getattr(route.view, 'cls', None)
        rule = getattr(route, 'rule', '')
        if view is not None and '<' not in rule:
            aliases.append('{}.{}'.format(view.__module__, view.__name__))
            aliases.append('{}.{}'.format(view.__module__.rsplit('.', 1)[0],
                                          view.__name__))
        urls.register_route(urls.Route(
            route.full_name, '/{}'.format(route.rule.lstrip('/')),
            endpoint=route.full_name, methods=list(route.methods),
            aliases=[alias for alias in aliases if alias != route.full_name]))


def register_routes(app):
    """Add the routes of the API to an application."""
    app.url_map.converters['format'] = FormatConverter

    for route in all_routes():
        endpoint = route.full_name
        _add_rule(app, route, route.rule, endpoint, named=True)
        _add_rule(app, route, with_format_suffix(route.rule),
                  '{}@format'.format(endpoint), named=False)


def _add_rule(app, route, rule, endpoint, named):
    """Add a single route, to the application and to the registry."""
    if not rule:
        return

    path = '/{}'.format(rule.lstrip('/'))
    app.add_url_rule(
        path,
        endpoint=endpoint,
        view_func=route.view,
        methods=list(API_METHODS),
        strict_slashes=TRAILING_SLASH,
        provide_automatic_options=False,
    )

    if not named:
        return

    urls.register_route(urls.Route(
        route.full_name, path, endpoint=endpoint,
        methods=list(API_METHODS)))


def with_format_suffix(rule):
    """Return the rule the format suffix of a route answers on."""
    if not rule:
        return rule
    if rule.endswith('/'):
        return '{}.<format>/'.format(rule[:-1])
    return '{}.<format>'.format(rule)
