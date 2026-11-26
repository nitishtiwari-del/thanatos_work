"""The category documents the recipe routes read and write."""

from __future__ import annotations

from core.models import Category
from app import fields
from app.serializers import ModelSerializer

CATEGORY_FIELDS = (
    'id', 'parent_category', 'name', 'title', 'title_h1',
    'description', 'content', 'slug', 'short_name',
    'full_category_name', 'created_at', 'updated_at',
)

CATEGORY_MODEL_FIELDS = {
    'id': (fields.IntegerField, {'read_only': True, 'label': 'ID'}),
    'parent_category': (
        fields.PrimaryKeyRelatedField,
        {'required': False, 'allow_null': True, 'related_model': Category},
    ),
    'name': (fields.CharField, {'max_length': 255}),
    'title': (fields.CharField, {'max_length': 255}),
    'title_h1': (fields.CharField, {'max_length': 255}),
    'description': (fields.CharField, {'required': False, 'allow_null': True,
                                       'allow_blank': True}),
    'content': (fields.CharField, {'required': False, 'allow_null': True,
                                   'allow_blank': True}),
    'slug': (fields.SlugField, {'max_length': 150}),
    'short_name': (fields.CharField, {'max_length': 100}),
    'created_at': (fields.DateTimeField, {'read_only': True}),
    'updated_at': (fields.DateTimeField, {'read_only': True}),
}


class CategoryReleatedSerializer(ModelSerializer):
    """A category nested inside another one, without its children."""

    model = Category
    declared_fields_order = CATEGORY_FIELDS
    model_fields = dict(CATEGORY_MODEL_FIELDS)
    unique_fields = ('name', 'title', 'slug', 'short_name')
    read_only_fields = ('id', 'slug', 'created_at', 'updated_at')

    full_category_name = fields.SerializerMethodField()

    @staticmethod
    def get_full_category_name(obj) -> str:
        return obj.full_category_name


class CategorySerializer(ModelSerializer):
    """A category, its direct children under ``categories``."""

    model = Category
    declared_fields_order = CATEGORY_FIELDS + ('categories',)
    model_fields = dict(CATEGORY_MODEL_FIELDS)
    unique_fields = ('name', 'title', 'slug', 'short_name')
    read_only_fields = ('id', 'slug', 'created_at', 'updated_at')

    full_category_name = fields.SerializerMethodField()
    categories = CategoryReleatedSerializer(
        many=True, required=False, read_only=True, source='category_set')

    @staticmethod
    def get_full_category_name(obj) -> str:
        return obj.full_category_name
