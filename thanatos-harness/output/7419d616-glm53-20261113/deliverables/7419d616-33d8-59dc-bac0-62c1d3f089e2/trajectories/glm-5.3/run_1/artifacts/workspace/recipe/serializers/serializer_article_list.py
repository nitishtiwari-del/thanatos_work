"""The article documents the collection lists."""

from __future__ import annotations

from app import fields
from app.serializers import ModelSerializer
from core.models import Article, Category, User


class ArticleListSerializer(ModelSerializer):
    """An article as the collection lists it, without its content."""

    model = Article
    declared_fields_order = (
        'id', 'title', 'title_h1', 'description', 'image', 'read_count',
        'image_url', 'slug', 'categories', 'user', 'username', 'is_active',
        'is_approval', 'created_at', 'updated_at',
    )
    model_fields = {
        'id': (fields.IntegerField, {'read_only': True, 'label': 'ID'}),
        'title': (fields.CharField, {'max_length': 255}),
        'title_h1': (fields.CharField, {'max_length': 255}),
        'description': (fields.CharField, {'max_length': None}),
        'image': (fields.ImageField,
                  {'max_length': 100, 'required': False, 'allow_null': True}),
        'read_count': (fields.IntegerField, {'read_only': True}),
        'slug': (fields.SlugField, {'max_length': 150}),
        'categories': (
            fields.PrimaryKeyRelatedField,
            {'many': True, 'related_model': Category},
        ),
        'user': (
            fields.PrimaryKeyRelatedField,
            {'required': False, 'allow_null': True, 'related_model': User},
        ),
        'is_active': (fields.BooleanField, {'required': False}),
        'is_approval': (fields.BooleanField, {'required': False}),
        'created_at': (fields.DateTimeField, {'read_only': True}),
        'updated_at': (fields.DateTimeField, {'read_only': True}),
    }
    unique_fields = ('title', 'slug')
    read_only_fields = ('id', 'slug', 'read_count', 'is_active',
                        'created_at', 'updated_at')

    image_url = fields.ReadOnlyField()
    username = fields.CharField(source='user.username', read_only=True)
