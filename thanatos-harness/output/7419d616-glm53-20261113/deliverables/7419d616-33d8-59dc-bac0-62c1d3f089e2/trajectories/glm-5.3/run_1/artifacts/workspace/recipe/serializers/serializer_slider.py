"""The slider documents."""

from __future__ import annotations

from app import fields
from app.serializers import ModelSerializer
from core.models import Slider, User


class SliderSerializer(ModelSerializer):
    """A slider, its picture addressed through ``image_url``."""

    model = Slider
    declared_fields_order = (
        'id', 'title', 'description', 'link', 'image', 'image_url', 'user',
        'username', 'is_active', 'is_approval', 'approval_user', 'is_delete',
        'created_at', 'updated_at',
    )
    model_fields = {
        'id': (fields.IntegerField, {'read_only': True, 'label': 'ID'}),
        'title': (fields.CharField, {'max_length': 255}),
        'description': (
            fields.CharField,
            {'required': False, 'allow_null': True, 'allow_blank': True},
        ),
        'link': (
            fields.CharField,
            {'required': False, 'allow_null': True, 'allow_blank': True},
        ),
        'image': (fields.ImageField,
                  {'max_length': 100, 'required': False, 'allow_null': True}),
        'user': (
            fields.PrimaryKeyRelatedField,
            {'required': False, 'allow_null': True, 'related_model': User},
        ),
        'is_active': (fields.BooleanField, {'required': False}),
        'is_approval': (fields.BooleanField, {'required': False}),
        'approval_user': (
            fields.PrimaryKeyRelatedField,
            {'required': False, 'allow_null': True, 'related_model': User},
        ),
        'is_delete': (fields.BooleanField, {'required': False}),
        'created_at': (fields.DateTimeField, {'read_only': True}),
        'updated_at': (fields.DateTimeField, {'read_only': True}),
    }
    unique_fields = ('title',)
    read_only_fields = ('id', 'is_delete', 'is_active', 'created_at',
                        'updated_at')

    image_url = fields.ReadOnlyField()
    username = fields.CharField(source='user.username', read_only=True)
