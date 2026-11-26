"""Authenticating a user with an email address and a password."""


class ModelBackend:
    """Authenticates a user against the stored hash of a password."""

    def authenticate(self, request=None, username=None, password=None, **kwargs):
        """Return the user the credentials belong to, ``None`` when unknown."""
        from core.models import get_user_model

        if username is None:
            username = kwargs.get(get_user_model().USERNAME_FIELD)
        if username is None or password is None:
            return None

        user_model = get_user_model()
        try:
            user = user_model.objects.get_by_natural_key(username)
        except user_model.DoesNotExist:
            # Run the hasher anyway, so an unknown email costs the same time.
            user_model().set_password(password)
            return None

        if user.check_password(password) and self.user_can_authenticate(user):
            return user
        return None

    def user_can_authenticate(self, user):
        """Return whether an authenticated user may use the API."""
        is_active = getattr(user, 'is_active', None)
        return is_active or is_active is None

    def get_user(self, pk):
        """Return the user of a primary key."""
        from core.models import get_user_model

        try:
            return get_user_model().objects.get(pk=pk)
        except get_user_model().DoesNotExist:
            return None


def authenticate(request=None, username=None, password=None, **kwargs):
    """Return the user the credentials authenticate, ``None`` when they do not."""
    backend = ModelBackend()
    return backend.authenticate(request, username=username, password=password,
                               **kwargs)
