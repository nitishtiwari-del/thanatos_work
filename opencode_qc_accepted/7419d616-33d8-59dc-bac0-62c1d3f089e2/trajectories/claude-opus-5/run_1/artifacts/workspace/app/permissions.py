"""Who may reach a route."""

from typing import Any

from app.wire import SAFE_METHODS  # noqa: F401  (re-exported)


class BasePermission:
    """A rule a request is checked against."""

    def has_permission(self, request: Any, view: Any) -> bool:
        return True

    def has_object_permission(self, request: Any, view: Any,
                              obj: Any) -> bool:
        return True


class AllowAny(BasePermission):
    """Let anybody through."""


class IsAuthenticated(BasePermission):
    """Let an identified caller through."""

    def has_permission(self, request: Any, view: Any) -> bool:
        return bool(request.user and request.user.is_authenticated)


class IsAdminUser(BasePermission):
    """Let a member of staff through."""

    def has_permission(self, request: Any, view: Any) -> bool:
        return bool(request.user and request.user.is_staff)


class IsAuthenticatedOrReadOnly(BasePermission):
    """Let anybody read and an identified caller write."""

    def has_permission(self, request: Any, view: Any) -> bool:
        return bool(
            request.method in SAFE_METHODS or
            (request.user and request.user.is_authenticated)
        )
