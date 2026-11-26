"""The serializer the list of articles answers with."""
from app.api.fields import CharField, ReadOnlyField
from app.api.serializers import ModelSerializer
from core.models import Article


class ArticleListSerializer(ModelSerializer):
    """An article of a list of articles."""

    image_url = ReadOnlyField()
    username = CharField(source='user.username', read_only=True)

    class Meta:
        model = Article
        fields = ('id', 'title', 'title_h1', 'description',
                  'image', 'read_count', 'image_url', 'slug', 'categories',
                  'user', 'username', 'is_active', 'is_approval', 'created_at',
                  'updated_at')
        read_only_fields = ('id', 'slug', 'read_count', 'is_active',
                            'created_at', 'updated_at')
