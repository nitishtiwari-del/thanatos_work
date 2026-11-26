"""The users the admin API answers with."""
from app.api.filters import FieldFilterBackend, SearchFilter
from app.api.permissions import IsAdminUser
from app.api.response import Response
from app.api.status import HTTP_400_BAD_REQUEST, HTTP_204_NO_CONTENT
from app.api.viewsets import ModelViewSet
from app.i18n import gettext
from core.models import get_user_model
from core.pagination import CustomPagination

from user.admin import serializers

User = get_user_model()


class AdminUserViewSet(ModelViewSet):
    """The users the staff of the site answers for."""

    serializer_class = serializers.AdminUserListSerializer
    permission_classes = [IsAdminUser]
    pagination_class = CustomPagination
    queryset = User.objects.all().order_by('-created_at')
    filter_backends = [SearchFilter, FieldFilterBackend]
    search_fields = ['email', 'name', 'surname']
    filterset_fields = ['is_active', 'is_staff', "is_ban"]
    http_method_names = ['get', 'patch', 'delete']

    def get_serializer_class(self):
        """Return the serializer the action of the request renders with."""
        if self.action == 'retrieve':
            return serializers.AdminUserDetailSerializer
        if self.action in ('update', 'partial_update'):
            return serializers.AdminUserActionSerializer
        return self.serializer_class

    def get_object(self):
        """Return the user an id addresses."""
        return User.objects.get(pk=self.kwargs.get('pk'))

    def destroy(self, request, *args, **kwargs):
        """Soft delete the user the request addresses."""
        user = self.get_object()
        if user == request.user:
            return Response(
                {"error": gettext('you_cannot_delete_your_own_account')},
                status=HTTP_400_BAD_REQUEST,
            )
        user.is_delete = True
        user.save()
        return Response(status=HTTP_204_NO_CONTENT)

    def partial_update(self, request, *args, **kwargs):
        """Refuse to change the user the request is authenticated as."""
        user = self.get_object()
        if user == request.user:
            return Response(
                {"error": gettext('you_cannot_modify_your_own_account')},
                status=HTTP_400_BAD_REQUEST,
            )
        return super().partial_update(request, *args, **kwargs)
