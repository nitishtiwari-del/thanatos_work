"""The permissions the routes check before the handler runs."""

from __future__ import annotations

SAFE_METHODS = ('GET', 'HEAD', 'OPTIONS')


class BasePermission:
    """The base of the permission checks a route runs."""

    message = None

    def has_permission(self, request, view) -> bool:
        return True

    def has_object_permission(self, request, view, obj) -> bool:
        return True


class AllowAny(BasePermission):
    """Anybody, identified or not."""

    def has_permission(self, request, view) -> bool:
        return True


class IsAuthenticated(BasePermission):
    """Only a caller the pipeline identified."""

    def has_permission(self, request, view) -> bool:
        return bool(request.user and request.user.is_authenticated)


class IsAdminUser(BasePermission):
    """Only a caller carrying the staff flag."""

    def has_permission(self, request, view) -> bool:
        return bool(request.user and request.user.is_staff)


class IsAuthenticatedOrReadOnly(BasePermission):
    """Anybody may read; only an identified caller may write."""

    def has_permission(self, request, view) -> bool:
        if request.method in SAFE_METHODS:
            return True
        return bool(request.user and request.user.is_authenticated)


class IsAuthenticatedAndOwner(BasePermission):
    """An identified caller who owns the object they act on."""

    message = 'You must be the owner of this object.'

    def has_permission(self, request, view) -> bool:
        return bool(request.user and request.user.is_authenticated)

    def has_object_permission(self, request, view, obj) -> bool:
        if request.method in SAFE_METHODS:
            return True
        if hasattr(obj, 'user'):
            return obj.user.id == request.user.id
        return False


class IsAuthenticatedAndOwnerOrAdmin(BasePermission):
    """The owner of the object, or a caller carrying the staff flag."""

    def has_object_permission(self, request, view, obj) -> bool:
        return bool(
            request.user
            and request.user.is_authenticated
            and (request.user.is_staff or obj.user == request.user)
        )
