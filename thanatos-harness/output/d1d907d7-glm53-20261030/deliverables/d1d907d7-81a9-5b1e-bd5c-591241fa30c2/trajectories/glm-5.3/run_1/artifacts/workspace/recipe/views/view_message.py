"""The messages the API answers with."""
from app.api.permissions import IsAuthenticated
from core.models import Message
from core.lookups import Q

from recipe import serializers
from recipe.permissions import IsAuthenticatedAndOwner

from app.api.viewsets import CreateModelMixin
from .baseview import BaseViewSet
from .filter_param import Inbox, Outbox, RulesFilter, Search


class MessageViewSet(BaseViewSet, CreateModelMixin):
    """The messages the users of the site send each other."""

    queryset = Message.objects
    serializer_class = serializers.MessageSerializer
    permission_classes_by_action = {
        'list': [IsAuthenticatedAndOwner],
        'retrieve': [IsAuthenticatedAndOwner],
        'create': [IsAuthenticated],
    }

    def get_queryset(self):
        """Return the messages the request asks for."""
        search = self.request.query_params.get('search', None)
        inbox = self.request.query_params.get('inbox', None)
        outbox = self.request.query_params.get('outbox', None)

        search_kwargs = {
            'subject__icontains': search,
        }

        inbox_kwargs = {
            'user': self.request.user,
        }

        outbox_kwargs = {
            'sender': self.request.user,
        }

        rules = [
            Search(search, **search_kwargs),
            Inbox(inbox, **inbox_kwargs),
            Outbox(outbox, **outbox_kwargs),
        ]

        kwargs = {
            'is_delete': False,
        }

        for item in RulesFilter(rules).get_res():
            kwargs.update(item.get_param())

        return self.queryset.filter(
            **kwargs
        ).filter(
            Q(user=self.request.user) | Q(sender=self.request.user),
        ).all().order_by('-id').distinct().all()
