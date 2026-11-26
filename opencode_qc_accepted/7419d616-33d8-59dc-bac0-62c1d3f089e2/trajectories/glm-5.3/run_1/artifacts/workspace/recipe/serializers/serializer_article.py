"""The article documents the recipe routes read and write."""

from __future__ import annotations

import base64

from app import exceptions, fields
from app.serializers import ModelSerializer
from core.models import Article, Category, User
from app.parsers import UploadedFile
from recipe.serializers.serializer_comment import CommentSerializer


class ArticleSerializer(ModelSerializer):
    """An article, its comments nested under ``comments``."""

    model = Article
    declared_fields_order = (
        'id', 'categories', 'title', 'title_h1', 'description', 'content',
        'image', 'read_count', 'image_url', 'slug', 'user', 'username',
        'is_active', 'is_approval', 'approval_user', 'is_delete', 'comments',
        'created_at', 'updated_at',
    )
    model_fields = {
        'id': (fields.IntegerField, {'read_only': True, 'label': 'ID'}),
        'categories': (
            fields.PrimaryKeyRelatedField,
            {'many': True, 'related_model': Category},
        ),
        'title': (fields.CharField, {'max_length': 255}),
        'title_h1': (fields.CharField, {'max_length': 255}),
        'description': (
            fields.CharField,
            {'max_length': None, 'required': False, 'allow_blank': True},
        ),
        'content': (
            fields.CharField,
            {'max_length': None, 'required': False, 'allow_blank': True},
        ),
        'image': (fields.ImageField,
                  {'max_length': 100, 'required': False, 'allow_null': True}),
        'read_count': (fields.IntegerField, {'read_only': True}),
        'slug': (fields.SlugField, {'max_length': 150}),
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
    unique_fields = ('title', 'slug')
    read_only_fields = ('id', 'slug', 'read_count', 'comments',
                        'created_at', 'updated_at')

    image_url = fields.ReadOnlyField()
    username = fields.CharField(source='user.username', read_only=True)
    comments = CommentSerializer(many=True, required=False, read_only=True)

    def validate(self, data):
        """Only the staff may raise the approval flag."""
        request = self.context.get('request')

        if 'is_approval' in data:
            if not request.user.is_staff and data['is_approval'] is True:
                raise exceptions.ValidationError({
                    'is_approval': (
                        'Onay durumunu sadece yöneticiler değiştirebilir.'
                    )
                })
            if data['is_approval'] is True:
                data['approval_user'] = request.user
            elif data['is_approval'] is False:
                data['approval_user'] = None
        return data

    def to_internal_value(self, data):
        """Read a base64 picture into an uploaded file."""
        if 'image' in data and data['image']:
            value = data['image']
            if isinstance(value, str) and value.startswith('data:image'):
                picture_format, encoded = value.strip().split(';base64,')
                extension = picture_format.split('/')[-1]

                if 'title' in data:
                    from core.models.model_user import slugify

                    filename = slugify(data['title'])[:50]
                else:
                    filename = 'temp'

                data = data.copy()
                data['image'] = UploadedFile(
                    '%s.%s' % (filename, extension),
                    base64.b64decode(encoded),
                )

        return super().to_internal_value(data)
