"""The ownership rules the recipe routes check."""

from app.permissions import BasePermission


class IsAuthenticatedAndOwner(BasePermission):
    """An identified caller who owns the object they act on."""

    def has_permission(self, request, view) -> bool:
        return bool(request.user and request.user.is_authenticated)

    def has_object_permission(self, request, view, obj) -> bool:
        if request.method in ('GET', 'HEAD', 'OPTIONS'):
            return True
        if hasattr(obj, 'user'):
            return obj.user.pk == request.user.pk
        return False


class IsAuthenticatedAndOwnerOrAdmin(BasePermission):
    """The owner of the object, or a caller carrying the staff flag."""

    def has_object_permission(self, request, view, obj) -> bool:
        return bool(
            request.user
            and request.user.is_authenticated
            and (request.user.is_staff or obj.user == request.user)
        )
