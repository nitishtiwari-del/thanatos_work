"""The view set every collection of the recipe API is built on."""
from app.api.authentication import TokenAuthentication
from app.api.permissions import AllowAny, IsAdminUser, IsAuthenticated
from app.api.viewsets import (GenericViewSet, ListModelMixin,
                              RetrieveModelMixin, UpdateModelMixin)
from app.authentication import CookieTokenAuthentication
from core.pagination import CustomPagination


class BaseViewSet(GenericViewSet,
                  ListModelMixin,
                  RetrieveModelMixin,
                  UpdateModelMixin):
    """The view set the collections of the recipe API answer with."""

    authentication_classes = (TokenAuthentication, CookieTokenAuthentication)
    permission_classes = (IsAuthenticated,)
    pagination_class = CustomPagination

    permission_classes_by_action = {'update': [IsAdminUser],
                                    'retrieve': [AllowAny],
                                    'list': [AllowAny]}

    def get_permissions(self):
        """Return the permissions the action of the request asks for."""
        by_action = self.permission_classes_by_action or {}
        permission_classes = by_action.get(self.action, self.permission_classes)
        return [permission() for permission in permission_classes]

    def perform_create(self, serializer):
        """Save the row the request describes, in the name of its user."""
        serializer.save(user=self.request.user)
