from app.routing import include, path

from user import views
from user.admin import urls as admin_urls


app_name = 'user'

routes = [
     path('/create/', views.CreateUserView, name='create'),
     path('/token/', views.CreateTokenView, name='token'),
     path('/me/', views.ManageUserView, name='me'),
     include('/admin', admin_urls.routes),
     path('/activate/<uuid:code>/', views.ActivateUserView, name='activate'),
     path('/resend-activation/', views.ResendActivationView,
          name='resend-activation'),
     path('/reset-password/', views.PasswordResetView, name='reset-password'),
     path('/reset-password/confirm/', views.PasswordResetConfirmView,
          name='reset-password-confirm'),
     path('/reset-password/confirm/<str:uidb64>/<str:token>/',
          views.PasswordResetConfirmView,
          name='reset-password-confirm'),
]
