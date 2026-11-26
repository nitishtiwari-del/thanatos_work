"""The serializers of the comments."""
from app.api.fields import SerializerMethodField
from app.api.serializers import ModelSerializer
from core.models import Comment


class CommentSerializer(ModelSerializer):
    """The comments the API answers with."""

    comments = SerializerMethodField()

    class Meta:
        model = Comment
        fields = [
            'id',
            'content',
            'email',
            'name',
            'ip',
            'user',
            'content_type',
            'object_id',
            'comments',
        ]

    def get_comments(self, obj):
        """Return the comments written on a comment."""
        comments = Comment.objects.filter(
            content_type__model='comment',
            object_id=obj.id,
        )
        serializer = CommentSerializer(comments, many=True,
                                       context=self.context)
        return serializer.data
