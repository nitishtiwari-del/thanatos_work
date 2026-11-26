from app.routing import Router
from app.views import APIRootView

from recipe import views

# /api/recipe/categories/1/
router = Router(root_view=APIRootView)
router.register('categories', views.CategoryViewSet)
router.register('articles', views.ArticleViewSet)
router.register('sliders', views.SliderViewSet)
router.register('comments', views.CommentViewSet)
router.register('messages', views.MessageViewSet)
app_name = 'recipe'

routes = router.routes
