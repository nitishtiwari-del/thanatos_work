"""The message documents."""

from __future__ import annotations

from app import fields
from app.serializers import ModelSerializer
from core.models import Message, User


class MessageSerializer(ModelSerializer):
    """A message between a sender and its recipient."""

    model = Message
    declared_fields_order = (
        'id', 'created_at', 'sender', 'user', 'subject', 'content', 'ip',
        'is_read', 'is_delete',
    )
    model_fields = {
        'id': (fields.IntegerField, {'read_only': True, 'label': 'ID'}),
        'created_at': (fields.DateTimeField, {'read_only': True}),
        'sender': (
            fields.PrimaryKeyRelatedField,
            {'required': False, 'allow_null': True, 'related_model': User},
        ),
        'user': (
            fields.PrimaryKeyRelatedField,
            {'required': False, 'allow_null': True, 'related_model': User},
        ),
        'subject': (fields.CharField, {'max_length': 255}),
        'content': (fields.CharField, {'max_length': None}),
        'ip': (fields.CharField, {'max_length': 100}),
        'is_read': (fields.BooleanField, {'required': False}),
        'is_delete': (fields.BooleanField, {'required': False}),
    }
    read_only_fields = ('id',)
