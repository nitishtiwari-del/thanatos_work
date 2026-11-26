"""The routes of the users of the site."""
import core.urls as urls

from user import views

app_name = 'user'


def list_routes():
    """Return every route the users of the site answer on."""
    return [
        urls.Route('user:create', '/api/user/create/',
                   view=views.CreateUserView.as_view(), methods=['POST']),
        urls.Route('user:token', '/api/user/token/',
                   view=views.CreateTokenView.as_view(), methods=['POST']),
        urls.Route('user:me', '/api/user/me/',
                   view=views.ManageUserView.as_view(),
                   methods=['GET', 'PUT', 'PATCH']),
        urls.Route('user:activate', '/api/user/activate/<code>/',
                   view=views.ActivateUserView.as_view(), methods=['GET']),
        urls.Route('user:resend-activation', '/api/user/resend-activation/',
                   view=views.ResendActivationView.as_view(), methods=['POST']),
        urls.Route('user:reset-password', '/api/user/reset-password/',
                   view=views.PasswordResetView.as_view(), methods=['POST']),
        urls.Route('user:reset-password-confirm', '/api/user/reset-password/confirm/',
                   view=views.PasswordResetConfirmView.as_view(), methods=['POST']),
        urls.Route('user:reset-password-confirm-token',
                   '/api/user/reset-password/confirm/<uidb64>/<token>/',
                   view=views.PasswordResetConfirmView.as_view(), methods=['GET']),
    ]
