"""The recipe routes."""

from recipe.views.view_article import ArticleViewSet
from recipe.views.view_category import CategoryViewSet
from recipe.views.view_comment import CommentViewSet
from recipe.views.view_message import MessageViewSet
from recipe.views.view_slider import SliderViewSet

__all__ = [
    'ArticleViewSet',
    'CategoryViewSet',
    'CommentViewSet',
    'MessageViewSet',
    'SliderViewSet',
]
