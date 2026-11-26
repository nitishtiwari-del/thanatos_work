"""The recipe documents."""

from recipe.serializers.serializer_article import ArticleSerializer
from recipe.serializers.serializer_article_list import ArticleListSerializer
from recipe.serializers.serializer_category import (CategoryReleatedSerializer,
                                                    CategorySerializer)
from recipe.serializers.serializer_comment import CommentSerializer
from recipe.serializers.serializer_message import MessageSerializer
from recipe.serializers.serializer_slider import SliderSerializer

__all__ = [
    'ArticleListSerializer',
    'ArticleSerializer',
    'CategoryReleatedSerializer',
    'CategorySerializer',
    'CommentSerializer',
    'MessageSerializer',
    'SliderSerializer',
]
