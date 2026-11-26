"""The ASGI application the project is served as."""

from functools import partial
from typing import Any

from starlette.routing import BaseRoute, Router

from app import settings
from app.middleware import RouteExceptionMiddleware, not_found
from app.routing import include, path_resolves
from app.utils import import_string
from recipe import urls as recipe_urls
from user import urls as user_urls


def build_routes() -> list[BaseRoute]:
    """The routes of the project, under the prefixes they are served at."""
    return [
        include('/api/recipe', recipe_urls.routes),
        include('/api/user', user_urls.routes),
    ]


def create_app() -> Any:
    """Build the ASGI application, middleware and all."""
    routes = build_routes()
    router = Router(routes=routes, redirect_slashes=False,
                    default=not_found)
    application = RouteExceptionMiddleware(router)
    resolver = partial(path_resolves, routes)
    for dotted_path in reversed(settings.MIDDLEWARE):
        application = import_string(dotted_path)(application,
                                                 resolver=resolver)
    return application


app = create_app()

application = app
