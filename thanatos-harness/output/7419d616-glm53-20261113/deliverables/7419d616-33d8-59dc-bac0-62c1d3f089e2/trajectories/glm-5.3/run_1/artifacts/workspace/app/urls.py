"""The route table the application serves.

The account table is mounted first, exactly where the retired stack mounted
it, so ``api/user/admin/`` resolves against the staff table it carries.
"""

from app.router import Router
from recipe.urls import urlpatterns as recipe_urlpatterns
from user.urls import urlpatterns as user_urlpatterns

urlpatterns = Router()
urlpatterns.include('api/user/', user_urlpatterns)
urlpatterns.include('api/recipe/', recipe_urlpatterns)


def resolver_path(path: str) -> str:
    """The path the table resolves, its leading slash the resolver's own."""
    return path[1:] if path.startswith('/') else path


def resolve(path: str):
    """The view and the arguments the path resolves to."""
    return urlpatterns.resolve(resolver_path(path))


def is_valid_path(path: str) -> bool:
    """True when the path resolves against the table."""
    return urlpatterns.is_valid_path(resolver_path(path))


def tried_entries(path: str) -> list:
    """The patterns a failed resolution lists, in the order tried."""
    return urlpatterns.tried(resolver_path(path))
