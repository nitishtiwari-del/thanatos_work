"""The staff account routes."""

from __future__ import annotations

from app import permissions, query, translation, wire
from app.generics import (
    DestroyModelMixin, GenericViewSet, ListModelMixin, RetrieveModelMixin,
    UpdateModelMixin,
)
from core.models import User
from user.admin import serializers


class AdminUserViewSet(GenericViewSet, ListModelMixin, RetrieveModelMixin,
                       UpdateModelMixin, DestroyModelMixin):
    """The staff directory of accounts."""

    queryset = User
    serializer_class = serializers.AdminUserListSerializer
    permission_classes = (permissions.IsAdminUser,)
    http_method_names = ('get', 'patch', 'delete')

    search_fields = ('email', 'name', 'surname')
    filterset_fields = ('is_active', 'is_staff', 'is_ban')

    def get_serializer_class(self):
        """The document the action renders and reads with."""
        if self.action == 'retrieve':
            return serializers.AdminUserDetailSerializer
        if self.action in ('update', 'partial_update'):
            return serializers.AdminUserActionSerializer
        return self.serializer_class

    def get_object(self):
        """An account by primary key."""
        return query.get_row(self.request.session, User,
                             pk=self.kwargs.get('pk'))

    def filter_queryset(self, results):
        """The directory, narrowed by the search and the flag filters."""
        from sqlalchemy import and_, or_

        session = self.request.session
        criteria = []

        for term in _search_terms(self.request.query_params.get('search')):
            criteria.append(or_(*[
                getattr(User, field).ilike('%%%s%%' % term)
                for field in self.search_fields
            ]))

        for field in self.filterset_fields:
            value = self.request.query_params.get(field)
            if value in ('true', 'false'):
                criteria.append(getattr(User, field).is_(value == 'true'))
            elif value in ('1', '0'):
                criteria.append(getattr(User, field).is_(value == '1'))

        if len(criteria) > 1:
            criteria = [and_(*criteria)]

        return query.filter(session, User, *criteria).order_by(
            User.created_at.desc()
        ).all()

    def destroy(self, request, *args, **kwargs):
        """Mark the account deleted, never the caller's own."""
        user = self.get_object()
        if user.pk == request.user.pk:
            return wire.json_response(
                {'error': translation.gettext(
                    'you_cannot_delete_your_own_account')},
                status=wire.HTTP_400_BAD_REQUEST,
            )
        user.is_delete = True
        user.save(request.session)
        return wire.no_content()

    def partial_update(self, request, *args, **kwargs):
        """Rewrite the flags, never on the caller's own account."""
        user = self.get_object()
        if user.pk == request.user.pk:
            return wire.json_response(
                {'error': translation.gettext(
                    'you_cannot_modify_your_own_account')},
                status=wire.HTTP_400_BAD_REQUEST,
            )
        return super().partial_update(request, *args, **kwargs)


def _search_terms(search):
    """The terms a search narrows on, split on commas and spaces."""
    if not search:
        return []
    return [term for term in search.replace(',', ' ').split() if term]
