"""The serializers of the categories."""
from app.api.serializers import ModelSerializer
from core.models import Category


class CategoryReleatedSerializer(ModelSerializer):
    """A category nested into the answer of another category."""

    class Meta:
        model = Category
        fields = (
            'id', 'parent_category', 'name', 'title', 'title_h1',
            'description', 'content', 'slug', 'short_name',
            'full_category_name', 'created_at', 'updated_at',
        )


class CategorySerializer(ModelSerializer):
    """The categories the API answers with."""

    categories = CategoryReleatedSerializer(
        many=True, required=False, read_only=True, source='category_set')

    class Meta:
        model = Category
        fields = ('id', 'parent_category', 'name', 'title', 'title_h1',
                  'description', 'content', 'slug', 'short_name',
                  'full_category_name', 'created_at', 'updated_at',
                  'categories',)
        read_only_fields = ('id', 'created_at', 'updated_at', 'slug')
