"""Permissions decide whether a request may reach a view."""

SAFE_METHODS = ('GET', 'HEAD', 'OPTIONS')


class BasePermission:
    """Base of every permission."""

    message = None
    code = None

    def has_permission(self, request, view):
        """Return ``True`` when the request may use the view."""
        return True

    def has_object_permission(self, request, view, obj):
        """Return ``True`` when the request may use the object."""
        return True


class AllowAny(BasePermission):
    """Allows any request."""

    def has_permission(self, request, view):
        return True


class IsAuthenticated(BasePermission):
    """Allows only requests of an authenticated user."""

    def has_permission(self, request, view):
        user = getattr(request, 'user', None)
        return bool(user and user.is_authenticated)


class IsAdminUser(BasePermission):
    """Allows only requests of a staff user."""

    def has_permission(self, request, view):
        user = getattr(request, 'user', None)
        return bool(user and user.is_authenticated and user.is_staff)


class IsAuthenticatedOrReadOnly(BasePermission):
    """Allows reading to anyone, everything else to an authenticated user."""

    def has_permission(self, request, view):
        if request.method in SAFE_METHODS:
            return True
        user = getattr(request, 'user', None)
        return bool(user and user.is_authenticated)
