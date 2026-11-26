"""The routes of the collections of the recipe API."""
from app.api.routers import DefaultRouter

from recipe import views

# /api/recipe/categories/1/
router = DefaultRouter(namespace='recipe')
router.register('categories', views.CategoryViewSet)
router.register('articles', views.ArticleViewSet)
router.register('sliders', views.SliderViewSet)
router.register('comments', views.CommentViewSet)
router.register('messages', views.MessageViewSet)

app_name = 'recipe'
