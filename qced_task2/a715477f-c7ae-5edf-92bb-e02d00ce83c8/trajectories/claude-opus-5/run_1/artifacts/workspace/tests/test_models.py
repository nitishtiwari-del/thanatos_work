from datetime import timedelta
from unittest import mock

import pytest
from social_core.exceptions import AuthAlreadyAssociated
from sqlalchemy.exc import IntegrityError

from social_flask.clearsocial import clearsocial
from social_flask.db import session
from social_flask.models import (
    AbstractUserSocialAuth,
    Association,
    Code,
    FlaskStorage,
    Nonce,
    Partial,
    User,
    UserSocialAuth,
)

from .conftest import count


class TestSocialAuthUser:
    def test_user_relationship_none(self, app):  # noqa: ARG002
        """Accessing User.social_user outside of the pipeline doesn't work"""
        user = User.create_user(username="randomtester")
        with pytest.raises(AttributeError):
            user.social_user  # noqa: B018

    def test_user_existing_relationship(self, app):  # noqa: ARG002
        """Accessing User.social_user outside of the pipeline doesn't work"""
        user = User.create_user(username="randomtester")
        UserSocialAuth(user=user, provider="my-provider", uid="1234").save()
        with pytest.raises(AttributeError):
            user.social_user  # noqa: B018

    def test_user_social_auth_relationship(self, app):  # noqa: ARG002
        user = User.create_user(username="randomtester")
        user_social = UserSocialAuth(user=user, provider="my-provider", uid="1234").save()
        assert user.social_auth == [user_social]
        assert user_social.user is user

    def test_get_social_auth(self, app):  # noqa: ARG002
        user = User.create_user(username="randomtester")
        user_social = UserSocialAuth(user=user, provider="my-provider", uid="1234").save()
        assert UserSocialAuth.get_social_auth("my-provider", "1234") == user_social

    def test_get_social_auth_none(self, app):  # noqa: ARG002
        assert UserSocialAuth.get_social_auth("my-provider", "1234") is None

    def test_cleanup(self, app):  # noqa: ARG002
        Code(email="first@example.com").save()
        Code(email="second@example.com").save()
        code = Code(email="expire@example.com").save()
        code.timestamp -= timedelta(days=30)
        code.save()

        verified = Code(email="verified@example.com", verified=True).save()
        verified.timestamp -= timedelta(days=30)
        verified.save()

        Partial().save()
        partial = Partial().save()
        partial.timestamp -= timedelta(days=30)
        partial.save()

        clearsocial()

        assert count(Code) == 3
        assert count(Partial) == 1

    def test_cleanup_age(self, app):  # noqa: ARG002
        code = Code(email="expire@example.com").save()
        code.timestamp -= timedelta(days=30)
        code.save()

        clearsocial(age_days=60)
        assert count(Code) == 1

        clearsocial(age_days=15)
        assert count(Code) == 0

    def test_cleanup_command(self, app):
        code = Code(email="expire@example.com").save()
        code.timestamp -= timedelta(days=30)
        code.save()

        result = app.test_cli_runner().invoke(args=["clearsocial"])

        assert result.exit_code == 0
        assert count(Code) == 0


class TestUserSocialAuth:
    @pytest.fixture(autouse=True)
    def _associated_user(self, user):
        self.user = user
        self.usa = UserSocialAuth(user=user, provider="my-provider", uid="1234").save()

    def test_changed(self):
        self.user.email = eml = "test@example.com"
        UserSocialAuth.changed(user=self.user)
        session.expire_all()
        assert UserSocialAuth.filter_users(username=self.user.username)[0].email == eml

    def test_set_extra_data(self):
        self.usa.set_extra_data({"a": "b"})
        session.expire_all()
        assert UserSocialAuth.get_social_auth("my-provider", "1234").extra_data == {"a": "b"}

    def test_set_extra_data_unchanged(self):
        self.usa.set_extra_data({})
        session.expire_all()
        assert UserSocialAuth.get_social_auth("my-provider", "1234").extra_data == {}

    def test_disconnect(self):
        m = mock.Mock()
        UserSocialAuth.disconnect(m)
        assert m.method_calls == [mock.call.delete()]

    def test_disconnect_entry(self):
        UserSocialAuth.disconnect(self.usa)
        assert count(UserSocialAuth) == 0

    def test_username_field(self):
        assert UserSocialAuth.username_field() == "username"
        with mock.patch(
            "social_flask.models.UserSocialAuth.user_model",
            return_value=mock.Mock(USERNAME_FIELD="test"),
        ):
            assert UserSocialAuth.username_field() == "test"

    def test_user_exists(self):
        assert UserSocialAuth.user_exists(username=self.user.username)
        assert not UserSocialAuth.user_exists(username="test")

    def test_get_username(self):
        assert UserSocialAuth.get_username(self.user) == self.user.username

    def test_create_user(self):
        created = UserSocialAuth.create_user(username="testuser")
        assert created.username == "testuser"
        assert created.id is not None

    def test_create_user_extra_fields(self):
        created = UserSocialAuth.create_user(username="testuser", first_name="Test", last_name="User")
        assert (created.first_name, created.last_name) == ("Test", "User")

    def test_create_user_unknown_field(self):
        with pytest.raises(TypeError):
            UserSocialAuth.create_user(username="testuser", unknown_field="x")

    def test_create_user_reraise(self):
        with pytest.raises(AuthAlreadyAssociated):
            UserSocialAuth.create_user(username=self.user.username, email=None)
        # The session stays usable after the integrity error
        assert UserSocialAuth.user_exists(username=self.user.username)

    def test_create_user_custom_username(self):
        """The username keyword is renamed to the configured username field"""
        with (
            mock.patch("social_flask.models.UserSocialAuth.username_field", return_value="email"),
            mock.patch("social_flask.models.User.create_user") as create_user,
        ):
            UserSocialAuth.create_user(username="other@example.com")

        assert create_user.call_args.kwargs == {"email": "other@example.com"}

    def test_create_user_keeps_username_column(self):
        """A model having both fields keeps the username value"""
        with (
            mock.patch("social_flask.models.UserSocialAuth.username_field", return_value="email"),
            mock.patch("social_flask.models.User.create_user") as create_user,
        ):
            UserSocialAuth.create_user(username="name", email="other@example.com")

        assert create_user.call_args.kwargs == {
            "email": "other@example.com",
            "username": "name",
        }

    def test_create_user_existing(self):
        with (
            mock.patch("social_flask.models.User.create_user", side_effect=IntegrityError("", "", Exception())),
            pytest.raises(AuthAlreadyAssociated),
        ):
            UserSocialAuth.create_user(username=self.user.email)

    def test_get_user(self):
        assert UserSocialAuth.get_user(pk=self.user.id) == self.user
        assert UserSocialAuth.get_user(pk=123) is None

    def test_get_user_inactive(self):
        self.user.is_active = False
        self.user.save()
        assert UserSocialAuth.get_user(pk=self.user.id) is None

    def test_get_users_by_email(self):
        assert UserSocialAuth.get_users_by_email(email=self.user.email).count() == 1
        # The lookup is case insensitive
        assert UserSocialAuth.get_users_by_email(email=self.user.email.upper()).count() == 1

        self.user.is_active = False
        self.user.save()
        assert UserSocialAuth.get_users_by_email(email=self.user.email).count() == 0

    def test_get_users_by_email_active_filter(self, app):
        self.user.is_active = False
        self.user.save()
        app.config["SOCIAL_AUTH_ACTIVE_USERS_FILTER"] = {}
        with app.app_context():
            assert UserSocialAuth.get_users_by_email(email=self.user.email).count() == 1

    def test_get_social_auth(self):
        usa = self.usa
        # Model
        assert UserSocialAuth.get_social_auth(provider=usa.provider, uid=usa.uid) == usa
        assert UserSocialAuth.get_social_auth(provider="a", uid="1") is None

        # Mixin
        assert super(AbstractUserSocialAuth, usa).get_social_auth(provider=usa.provider, uid=usa.uid) == usa
        assert super(AbstractUserSocialAuth, usa).get_social_auth(provider="a", uid="1") is None

    def test_get_social_auth_int_uid(self):
        usa = self.usa
        int_uid = int(usa.uid)

        # Model
        assert UserSocialAuth.get_social_auth(provider=usa.provider, uid=int_uid) == usa

        # Mixin
        assert super(AbstractUserSocialAuth, usa).get_social_auth(provider=usa.provider, uid=int_uid) == usa

    def test_get_social_auth_for_user(self):
        qs = UserSocialAuth.get_social_auth_for_user(user=self.user, provider=self.usa.provider, id=self.usa.id)
        assert qs.count() == 1
        assert list(qs) == [self.usa]

        assert UserSocialAuth.get_social_auth_for_user(user=self.user, provider="other").count() == 0
        assert UserSocialAuth.get_social_auth_for_user(user=self.user).count() == 1

    def test_create_social_auth(self):
        usa = UserSocialAuth.create_social_auth(user=self.user, provider="test", uid=1)
        assert usa.uid == "1"
        assert str(usa) == str(self.user)

    def test_allowed_to_disconnect(self):
        assert not UserSocialAuth.allowed_to_disconnect(self.user, "my-provider")
        assert UserSocialAuth.allowed_to_disconnect(self.user, "other-provider")
        assert UserSocialAuth.allowed_to_disconnect(self.user, "my-provider", association_id=self.usa.id + 1)
        assert not UserSocialAuth.allowed_to_disconnect(self.user, "my-provider", association_id=self.usa.id)

        self.user.password = "pwd"  # noqa: S105
        self.user.save()
        assert UserSocialAuth.allowed_to_disconnect(self.user, "my-provider")

    def test_username_max_length(self):
        assert UserSocialAuth.username_max_length() == 150

    def test_user_model(self, app):
        assert UserSocialAuth.user_model() is User
        app.config["SOCIAL_AUTH_USER_MODEL"] = "social_flask.models.User"
        with app.app_context():
            assert UserSocialAuth.user_model() is User


class TestUser:
    def test_create_user_defaults(self, app):  # noqa: ARG002
        user = User.create_user(username="testuser")
        assert user.email == ""
        assert user.password == ""
        assert user.is_active is True
        assert not user.has_usable_password()
        assert user.is_authenticated
        assert str(user) == "testuser"

    def test_create_user_password(self, app):  # noqa: ARG002
        user = User.create_user(username="testuser", password="pwd")  # noqa: S106
        assert user.has_usable_password()

    def test_delete(self, app):  # noqa: ARG002
        user = User.create_user(username="testuser")
        user.delete()
        assert count(User) == 0


class TestNonce:
    def test_use(self, app):  # noqa: ARG002
        assert count(Nonce) == 0
        assert Nonce.use(server_url="/", timestamp=1, salt="1")
        assert not Nonce.use(server_url="/", timestamp=1, salt="1")
        assert count(Nonce) == 1

    def test_get_delete(self, app):  # noqa: ARG002
        Nonce.use(server_url="/", timestamp=1, salt="1")
        nonce = Nonce.get(server_url="/", salt="1")
        assert nonce.timestamp == 1
        Nonce.delete(nonce)
        assert count(Nonce) == 0


class TestAssociation:
    def test_store_get_remove(self, app):  # noqa: ARG002
        Association.store(
            server_url="/",
            association=mock.Mock(handle="a", secret=b"b", issued=1, lifetime=2, assoc_type="c"),
        )

        qs = Association.get(handle="a")
        assert qs.count() == 1
        assert qs[0].secret == "Yg==\n"

        Association.remove(ids_to_delete=[qs.first().id])
        assert count(Association) == 0

    def test_store_updates_existing(self, app):  # noqa: ARG002
        Association.store(
            server_url="/",
            association=mock.Mock(handle="a", secret=b"b", issued=1, lifetime=2, assoc_type="c"),
        )
        Association.store(
            server_url="/",
            association=mock.Mock(handle="a", secret=b"c", issued=3, lifetime=4, assoc_type="d"),
        )

        assert count(Association) == 1
        stored = Association.get(handle="a").first()
        assert (stored.secret, stored.issued, stored.lifetime, stored.assoc_type) == ("Yw==\n", 3, 4, "d")


class TestCode:
    def test_get_code(self, app):  # noqa: ARG002
        code1 = Code(email="test@example.com", code="abc").save()
        assert Code.get_code(code="abc") == code1
        assert Code.get_code(code="xyz") is None


class TestPartial:
    def test_load_destroy(self, app):  # noqa: ARG002
        token_value = "x"  # noqa: S105
        p = Partial(token=token_value, backend="y", data={}).save()
        assert Partial.load(token=token_value) == p
        assert Partial.load(token="y") is None  # noqa: S106

        Partial.destroy(token=token_value)
        assert count(Partial) == 0

    def test_destroy_unknown_token(self, app):  # noqa: ARG002
        Partial.destroy(token="unknown")  # noqa: S106
        assert count(Partial) == 0

    def test_data_is_mutation_tracked(self, app):  # noqa: ARG002
        partial = Partial(token="x", backend="y").save()  # noqa: S106
        assert partial.data == {}

        partial.kwargs = {"a": "b"}
        partial.save()
        session.expire_all()

        assert Partial.load("x").data == {"kwargs": {"a": "b"}}


class TestFlaskStorage:
    def test_is_integrity_error(self):
        assert FlaskStorage.is_integrity_error(IntegrityError("", "", Exception()))
        assert not FlaskStorage.is_integrity_error(ValueError())

    def test_models(self):
        assert FlaskStorage.user is UserSocialAuth
        assert FlaskStorage.nonce is Nonce
        assert FlaskStorage.association is Association
        assert FlaskStorage.code is Code
        assert FlaskStorage.partial is Partial
