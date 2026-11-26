from app.routing import Router
from app.views import APIRootView

from user.admin.views.view_user_admin import AdminUserViewSet
from user.admin.views.view_page_visit import PageVisitViewSet

app_name = 'admin'

router = Router(root_view=APIRootView)
router.register('users', AdminUserViewSet, basename='users')
router.register('page-visits', PageVisitViewSet, basename='page-visits')

routes = router.routes
