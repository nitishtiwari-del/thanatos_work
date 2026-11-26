from typing import Any

from app.permissions import SAFE_METHODS, BasePermission


class IsAuthenticatedAndOwner(BasePermission):
    message = 'You must be the owner of this object.'

    def has_permission(self, request: Any, view: Any) -> bool:
        return bool(request.user and request.user.is_authenticated)

    def has_object_permission(self, request: Any, view: Any,
                              obj: Any) -> bool:

        if request.method in SAFE_METHODS:
            return True

        owner = getattr(obj, 'user', None)
        if owner is None:
            return False
        return owner.id == request.user.id


class IsAuthenticatedAndOwnerOrAdmin(BasePermission):
    def has_object_permission(self, request: Any, view: Any,
                              obj: Any) -> bool:
        # For admin or owner permission
        return bool(
            request.user and
            request.user.is_authenticated and
            (request.user.is_staff or obj.user == request.user)
        )
