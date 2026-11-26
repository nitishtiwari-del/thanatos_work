"""Authentication finds the user a request comes from."""

class BaseAuthentication:
    """Base of every authenticator."""

    def authenticate(self, request):
        """Return ``(user, auth)`` or ``None`` when unknown."""
        raise NotImplementedError('authenticate() must be implemented')

    def authenticate_header(self, request):
        """Return the value of the ``WWW-Authenticate`` header of a 401."""
        return None


class _AnonymousUser:
    """The user of a request nobody authenticated."""

    id = None
    pk = None
    email = None
    username = None
    name = None
    surname = None
    is_active = False
    is_staff = False
    is_superuser = False
    is_authenticated = False
    is_anonymous = True

    def __str__(self):
        return 'AnonymousUser'

    def __repr__(self):
        return 'AnonymousUser'

    def __bool__(self):
        return True

    def __eq__(self, other):
        return isinstance(other, _AnonymousUser)

    def __hash__(self):
        return hash('AnonymousUser')

    def check_password(self, password):
        return False

    def get_username(self):
        return None

    def has_perm(self, perm, obj=None):
        return False

    def has_perms(self, perm_list, obj=None):
        return False

    @property
    def is_delete(self):
        return False


AnonymousUser = _AnonymousUser


class TokenAuthentication(BaseAuthentication):
    """Authenticates a request from its ``Authorization: Token <key>`` header."""

    keyword = 'Token'
    model = None

    def authenticate(self, request):
        header = _header_of(request)
        if not header:
            return None

        return self._authenticate_header(request, header)

    def _authenticate_header(self, request, header):
        from app.api.exceptions import AuthenticationFailed
        from app.i18n import gettext

        parts = header.split()

        if len(parts) == 1:
            raise AuthenticationFailed(
                gettext('Invalid token header. No credentials provided.'))
        if len(parts) > 2:
            raise AuthenticationFailed(
                gettext('Invalid token header. Token string should not contain spaces.'))

        keyword, token = parts[0], parts[1]
        if keyword.lower() != self.keyword.lower():
            return None

        return self.authenticate_credentials(token)

    def authenticate_credentials(self, key):
        from app.api.exceptions import AuthenticationFailed
        from app.i18n import gettext
        from core.models import Token

        model = self.get_model()
        try:
            token = model.objects.get(key=key)
        except model.DoesNotExist:
            raise AuthenticationFailed(gettext('Invalid token.'))

        user = token.user
        if not user.is_active:
            raise AuthenticationFailed(gettext('User inactive or deleted.'))
        return (user, token)

    def get_model(self):
        if self.model is not None:
            return self.model
        from core.models import Token
        return Token

    def authenticate_header(self, request):
        return self.keyword


def _header_of(request):
    """Return the ``Authorization`` header of a request."""
    headers = getattr(request, 'headers', None)
    if headers is None:
        return None
    try:
        return headers.get('Authorization')
    except AttributeError:
        return None
