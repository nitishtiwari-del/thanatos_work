"""The account route table.

The routes are plain patterns rather than router generated ones, so no format
suffix exists on them; the staff table is mounted under ``admin/``.
"""

from app.router import Router
from user import views
from user.admin.urls import urlpatterns as admin_urlpatterns

router = Router()
router.route('create/', views.CreateUserView, 'create')
router.route('token/', views.CreateTokenView, 'token')
router.route('me/', views.ManageUserView, 'me')
router.include('admin/', admin_urlpatterns, 'admin')
router.route('activate/<uuid:code>/', views.ActivateUserView, 'activate')
router.route('resend-activation/', views.ResendActivationView,
             'resend-activation')
router.route('reset-password/', views.PasswordResetView, 'reset-password')
router.route('reset-password/confirm/', views.PasswordResetConfirmView,
             'reset-password-confirm')
router.route('reset-password/confirm/<str:uidb64>/<str:token>/',
             views.PasswordResetConfirmView, 'reset-password-confirm')

urlpatterns = router
