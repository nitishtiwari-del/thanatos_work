"""The comment documents, their replies nested."""

from __future__ import annotations

from sqlalchemy.orm import object_session

from app import fields, query
from app.serializers import ModelSerializer
from core.models import Comment, ContentType, User


class CommentSerializer(ModelSerializer):
    """A comment, the replies it carries nested under ``comments``."""

    model = Comment
    declared_fields_order = (
        'id', 'content', 'email', 'name', 'ip', 'user', 'content_type',
        'object_id', 'comments',
    )
    model_fields = {
        'id': (fields.IntegerField, {'read_only': True, 'label': 'ID'}),
        'content': (fields.CharField,
                    {'max_length': None, 'required': False,
                     'allow_blank': True}),
        'email': (fields.CharField, {'max_length': 100}),
        'name': (fields.CharField, {'max_length': 50}),
        'ip': (fields.CharField, {'max_length': 100}),
        'user': (
            fields.PrimaryKeyRelatedField,
            {'required': False, 'allow_null': True, 'related_model': User},
        ),
        'content_type': (
            fields.PrimaryKeyRelatedField,
            {'related_model': ContentType},
        ),
        'object_id': (fields.IntegerField, {}),
    }
    read_only_fields = ('id',)

    comments = fields.SerializerMethodField()

    @staticmethod
    def get_comments(obj) -> list:
        """The replies written against this comment."""
        session = object_session(obj)
        comment_type = ContentType.get_for_model(session, Comment)
        return CommentSerializer(
            query.filter(
                session, Comment,
                Comment.content_type_id == comment_type.pk,
                Comment.object_id == obj.pk,
            ).order_by(Comment.id),
            many=True,
        ).data
