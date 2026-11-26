"""The message routes."""

from sqlalchemy import or_

from app import permissions, query
from app.generics import CreateModelMixin
from core.models import Message
from recipe import serializers
from recipe.views.baseview import BaseViewSet
from recipe.views.filter_param import Inbox, Outbox, RulesFilter, Search


class MessageViewSet(BaseViewSet, CreateModelMixin):
    queryset = Message
    serializer_class = serializers.MessageSerializer
    permission_classes_by_action = {
        'list': [permissions.IsAuthenticatedAndOwner],
        'retrieve': [permissions.IsAuthenticatedAndOwner],
        'create': [permissions.IsAuthenticated],
    }

    def filter_queryset(self, results=None):
        """The messages the caller is a party to, soft deleted ones hidden."""
        session = self.request.session
        user = self.request.user
        search = self.request.query_params.get('search', None)
        inbox = self.request.query_params.get('inbox', None)
        outbox = self.request.query_params.get('outbox', None)

        search_kwargs = {'subject__icontains': search}
        inbox_kwargs = {'user': user}
        outbox_kwargs = {'sender': user}

        rules = [
            Search(search, **search_kwargs),
            Inbox(inbox, **inbox_kwargs),
            Outbox(outbox, **outbox_kwargs),
        ]

        criteria = [Message.is_delete.is_(False)]

        for rule in RulesFilter(rules):
            if rule.is_check():
                for name, value in rule.get_param().items():
                    if name == 'subject__icontains':
                        criteria.append(
                            Message.subject.ilike('%%%s%%' % value))
                    elif name == 'user':
                        criteria.append(Message.user_id == user.pk)
                    elif name == 'sender':
                        criteria.append(Message.sender_id == user.pk)

        criteria.append(or_(Message.user_id == user.pk,
                            Message.sender_id == user.pk))

        return query.filter(session, Message, *criteria).order_by(
            Message.id.desc()
        )

    def get_object(self):
        """A message by primary key, hidden from anybody outside the talk."""
        return self.filter_queryset().by(
            pk=self.kwargs.get('pk')).get_object_or_404()
