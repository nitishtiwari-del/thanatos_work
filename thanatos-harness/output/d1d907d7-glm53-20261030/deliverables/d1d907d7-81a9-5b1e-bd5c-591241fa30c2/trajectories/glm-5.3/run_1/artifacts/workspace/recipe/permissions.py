"""The permissions of the collections of the recipe API."""
from app.api.messages import ONLY_OWNER
from app.api.permissions import SAFE_METHODS, BasePermission
from core.models import Article


class IsAuthenticatedAndOwner(BasePermission):
    """Allows reading to anyone, writing to the owner of a row."""

    message = ONLY_OWNER

    def has_permission(self, request, view):
        """Allow the request of an authenticated user."""
        return bool(request.user and request.user.is_authenticated)

    def has_object_permission(self, request, view, obj):
        """Allow writing to the owner of the row."""
        if request.method in SAFE_METHODS:
            return True

        if hasattr(obj, 'user'):
            return obj.user.id == request.user.id
        return False


class IsAuthenticatedAndOwnerOrAdmin(BasePermission):
    """Allows writing to the owner of a row and to a staff user."""

    def has_object_permission(self, request, view, obj):
        """Allow writing to the owner of the row and to a staff user."""
        return bool(
            request.user and
            request.user.is_authenticated and
            (request.user.is_staff or obj.user == request.user)
        )


class IsAuthenticatedAndOwnerOld(BasePermission):
    """Allows writing to the owner of the article a request names."""

    def has_permission(self, request, view):
        """Allow the request when the article belongs to its user."""
        result = False
        try:
            Article.objects.select_related('user').get(
                id=view.kwargs.get('id'),
                user_id=view.kwargs.get('user_id'),
            )
            result = True
        except Article.DoesNotExist:
            result = False
        if request.user.is_superuser:
            result = True
        return result
