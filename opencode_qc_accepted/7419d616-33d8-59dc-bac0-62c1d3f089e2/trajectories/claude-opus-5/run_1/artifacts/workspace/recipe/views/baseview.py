from typing import Any

from app import views
from app.authentication import CookieTokenAuthentication, TokenAuthentication
from app.permissions import AllowAny, IsAdminUser, IsAuthenticated


class BaseViewSet(views.GenericViewSet,
                  views.ListModelMixin,
                  views.RetrieveModelMixin,
                  views.UpdateModelMixin,
                  ):
    """What the collections of the recipe API share."""

    authentication_classes = (TokenAuthentication, CookieTokenAuthentication)
    permission_classes = (IsAuthenticated,)

    permission_classes_by_action = {'update': [IsAdminUser],
                                    'retrieve': [AllowAny],
                                    'list': [AllowAny]}

    def get_permissions(self) -> list[Any]:
        """The rules of the action in hand, or the rules of the view set."""
        permissions = self.permission_classes_by_action.get(
            self.action, self.permission_classes)
        return [permission() for permission in permissions]

    def perform_create(self, serializer: Any) -> None:
        serializer.save(user=self.request.user)
