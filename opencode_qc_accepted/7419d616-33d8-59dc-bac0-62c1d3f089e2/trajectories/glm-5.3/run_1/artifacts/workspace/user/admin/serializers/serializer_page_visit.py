"""The page visit documents the staff routes read."""

from __future__ import annotations

from app import fields
from app.serializers import ModelSerializer
from core.models import PageVisit, User
from core.models.model_page_visit import DEVICE_TYPE_CHOICES, METHOD_CHOICES


class PageVisitSerializer(ModelSerializer):
    """A page visit.

    The document names ``session_id`` and ``extra_data``, two columns the
    table does not carry, so building it fails exactly as the retired stack's
    own model serializer did.
    """

    model = PageVisit
    declared_fields_order = (
        'id', 'user', 'path', 'timestamp', 'ip_address', 'user_agent',
        'referrer', 'method', 'device_type', 'language', 'session_id',
        'extra_data',
    )
    model_fields = {
        'id': (fields.IntegerField, {'read_only': True, 'label': 'ID'}),
        'user': (
            fields.PrimaryKeyRelatedField,
            {'required': False, 'allow_null': True, 'related_model': User},
        ),
        'path': (fields.CharField, {'max_length': 255}),
        'timestamp': (fields.DateTimeField, {'read_only': True}),
        'ip_address': (fields.CharField, {'required': False,
                                          'allow_null': True,
                                          'max_length': 39}),
        'user_agent': (
            fields.CharField,
            {'required': False, 'allow_null': True, 'allow_blank': True,
             'max_length': None}),
        'referrer': (fields.CharField, {'required': False, 'allow_null': True,
                                        'allow_blank': True,
                                        'max_length': 500}),
        'method': (fields.ChoiceField,
                   {'choices': METHOD_CHOICES}),
        'device_type': (fields.ChoiceField,
                        {'choices': DEVICE_TYPE_CHOICES}),
        'language': (fields.CharField, {'required': False, 'allow_null': True,
                                        'allow_blank': True,
                                        'max_length': 10}),
    }
    read_only_fields = ('timestamp',)
