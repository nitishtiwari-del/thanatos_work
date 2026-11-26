"""The user model, the way the account routes rely on it."""

import pytest

from core.models import User


class TestUserModel:

    def test_create_user_with_email_successful(self, database):
        email = 'email@hotmail.com'
        password = '123qwe'
        user = User.objects.create_user(
            database, email=email, password=password,
        )

        assert user.email == email
        assert user.check_password(password)

    def test_new_user_email_normalized(self, database):
        email = 'email@HOTMAIL.com'
        user = User.objects.create_user(database, email, 'qwe123')

        assert user.email == email.lower()

    def test_new_user_invalid_email(self, database):
        with pytest.raises(ValueError):
            User.objects.create_user(database, None, '123qwe')

    def test_create_new_superuser(self, database):
        user = User.objects.create_superuser(
            database, 'email@hotmail.com', '123qwe')

        assert user.is_superuser is True
        assert user.is_staff is True
