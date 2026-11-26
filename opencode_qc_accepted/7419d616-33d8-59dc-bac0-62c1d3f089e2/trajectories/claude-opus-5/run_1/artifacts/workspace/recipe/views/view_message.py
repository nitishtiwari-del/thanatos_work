from typing import Any

from sqlalchemy import or_, select

from app import views
from app.permissions import IsAuthenticated

from core.models import Message

from recipe import serializers
from recipe.permissions import IsAuthenticatedAndOwner

from .baseview import BaseViewSet
from .filter_param import Inbox, Outbox, RulesFilter, Search


class MessageViewSet(BaseViewSet, views.CreateModelMixin):
    """The messages accounts sent one another."""

    model = Message
    serializer_class = serializers.MessageSerializer
    permission_classes_by_action = {
        'list': [IsAuthenticatedAndOwner],
        'retrieve': [IsAuthenticatedAndOwner],
        'create': [IsAuthenticated]
    }

    def get_queryset(self) -> Any:
        search = self.request.query_params.get('search', None)
        inbox = self.request.query_params.get('inbox', None)
        outbox = self.request.query_params.get('outbox', None)

        rules = [
            Search(search, lambda: Message.subject.ilike(f'%{search}%')),
            Inbox(inbox, lambda: Message.user == self.request.user),
            Outbox(outbox, lambda: Message.sender == self.request.user),
        ]

        conditions = [
            Message.is_delete.is_(False),
        ]

        rf = RulesFilter(rules)
        for item in rf.get_res():
            if item.is_check():
                conditions.extend(item.get_param())

        return select(Message).where(
            *conditions
        ).where(
            or_(Message.user == self.request.user,
                Message.sender == self.request.user)
        ).order_by(Message.id.desc()).distinct()
