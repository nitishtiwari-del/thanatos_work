"""The serializer the messages answer with."""
from app.api.serializers import ModelSerializer
from core.models import Message


class MessageSerializer(ModelSerializer):
    """A message a user sent to another user."""

    class Meta:
        model = Message
        fields = ('id', 'created_at', 'sender', 'user', 'subject', 'content',
                  'ip', 'is_read', 'is_delete',)
        read_only_fields = ('id',)
