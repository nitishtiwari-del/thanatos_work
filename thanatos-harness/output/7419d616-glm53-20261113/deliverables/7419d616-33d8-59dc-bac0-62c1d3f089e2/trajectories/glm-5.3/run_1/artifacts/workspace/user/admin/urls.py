"""The staff route table."""

from app.router import Router
from user.admin.views import AdminUserViewSet, PageVisitViewSet

router = Router()
router.register('users', AdminUserViewSet, 'users')
router.register('page-visits', PageVisitViewSet, 'page-visits')

urlpatterns = router
