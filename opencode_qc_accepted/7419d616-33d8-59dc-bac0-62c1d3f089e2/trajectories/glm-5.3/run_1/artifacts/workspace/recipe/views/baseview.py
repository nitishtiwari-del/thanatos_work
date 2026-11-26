"""The base the recipe routes share."""

from app import permissions
from app.generics import (
    GenericViewSet, ListModelMixin, RetrieveModelMixin, UpdateModelMixin,
)


class BaseViewSet(GenericViewSet, ListModelMixin, RetrieveModelMixin,
                  UpdateModelMixin):
    """A route that lists, reads and rewrites the rows of one model.

    The permission is chosen by the action the request resolves to, falling
    through to bare authentication when the action names none.
    """

    authentication_classes = (
        'app.authentication.TokenAuthentication',
        'app.authentication.CookieTokenAuthentication',
    )
    permission_classes = (permissions.IsAuthenticated,)
    permission_classes_by_action = {'update': [permissions.IsAdminUser],
                                    'retrieve': [permissions.AllowAny],
                                    'list': [permissions.AllowAny]}

    def get_permissions(self) -> list:
        try:
            by_action = self.permission_classes_by_action[self.action]
            return [permission() for permission in by_action]
        except KeyError:
            return [permission() for permission in self.permission_classes]

    def perform_create(self, serializer):
        """Own the row the caller writes."""
        serializer.save(user=self.request.user)
