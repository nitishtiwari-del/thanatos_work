from typing import Any

from sqlalchemy import select

from app import views, wire
from app.filters import FieldFilter, SearchFilter
from app.permissions import IsAdminUser
from app.translation import gettext as _
from app.wire import Response

from core.models import User

from user.admin import serializers


class AdminUserViewSet(views.ModelViewSet):
    """The directory of the accounts."""

    serializer_class = serializers.AdminUserListSerializer
    permission_classes = [IsAdminUser]
    model = User
    filter_backends = [SearchFilter, FieldFilter]
    search_fields = ['email', 'name', 'surname']
    filterset_fields = ['is_active', 'is_staff', "is_ban"]
    http_method_names = ['get', 'patch', 'delete']

    def get_queryset(self) -> Any:
        return select(User).order_by(User.created_at.desc())

    def get_serializer_class(self) -> Any:
        if self.action == 'retrieve':
            return serializers.AdminUserDetailSerializer
        if self.action in ['update', 'partial_update']:
            return serializers.AdminUserActionSerializer
        return self.serializer_class

    def get_object(self) -> User:
        key = self.kwargs.get('pk')
        return self.request.db.scalars(
            select(User).where(User.id == key)).one()

    def destroy(self, request: Any, *args: Any, **kwargs: Any) -> Response:
        user = self.get_object()
        if user == request.user:
            return Response(
                {"error": _('you_cannot_delete_your_own_account')},
                status=wire.HTTP_400_BAD_REQUEST
            )
        user.is_delete = True
        user.save(request.db)
        return Response(status=wire.HTTP_204_NO_CONTENT)

    def partial_update(self, request: Any, *args: Any,
                       **kwargs: Any) -> Response:
        user = self.get_object()
        if user == request.user:
            return Response(
                {"error": _('you_cannot_modify_your_own_account')},
                status=wire.HTTP_400_BAD_REQUEST
            )
        return super().partial_update(request, *args, **kwargs)
