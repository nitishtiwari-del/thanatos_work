"""The routes of the admin API."""
from app.api.routers import DefaultRouter

from user.admin.views.view_page_visit import PageVisitViewSet
from user.admin.views.view_user_admin import AdminUserViewSet

app_name = 'admin'  # admin namespace için gerekli

router = DefaultRouter(namespace='user:admin')
router.register('users', AdminUserViewSet, basename='users')
router.register('page-visits', PageVisitViewSet, basename='page-visits')
