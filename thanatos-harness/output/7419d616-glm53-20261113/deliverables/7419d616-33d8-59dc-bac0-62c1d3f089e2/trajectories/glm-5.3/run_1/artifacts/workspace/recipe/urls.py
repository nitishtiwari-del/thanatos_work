"""The recipe route table.

The router binds a collection and a detail route per registered viewset, and
the format suffixes exist beside them, the way the retired router generated
them. The router's own table is mounted under an empty prefix, the way the
module mounted it, so a pattern the table lists names the prefix it sits in.
"""

from app.router import Router
from recipe.views import (
    ArticleViewSet, CategoryViewSet, CommentViewSet, MessageViewSet,
    SliderViewSet,
)

router = Router()
router.register('categories', CategoryViewSet)
router.register('articles', ArticleViewSet)
router.register('sliders', SliderViewSet)
router.register('comments', CommentViewSet)
router.register('messages', MessageViewSet)

urlpatterns = Router()
urlpatterns.include('', router)
