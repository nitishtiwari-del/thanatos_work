"""Tests for the SQLAlchemy models and the storage mixins."""

from __future__ import annotations

from collections.abc import Iterable
from datetime import timedelta
from unittest import mock

import pytest
from sqlalchemy import select
from sqlalchemy.exc import IntegrityError
from social_core.exceptions import AuthAlreadyAssociated

from social_flask.clearsocial import clearsocial
from social_flask.db import QuerySet, session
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


class TestSocialAuthUser:
    @pytest.mark.usefixtures("app")
    def test_user_relationship_none(self):
        """Accessing User.social_user outside of the pipeline doesn't work"""
        user = User.create_user("randomtester")
        with pytest.raises(AttributeError):
            user.social_user  # noqa: B018

    @pytest.mark.usefixtures("app")
    def test_user_existing_relationship(self):
        """Accessing User.social_user outside of the pipeline doesn't work"""
        user = User.create_user("randomtester")
        UserSocialAuth.create_social_auth(user=user, provider="my-provider", uid="1234")
        with pytest.raises(AttributeError):
            user.social_user  # noqa: B018

    @pytest.mark.usefixtures("app")
    def test_get_social_auth(self):
        user = User.create_user("randomtester")
        user_social = UserSocialAuth.create_social_auth(user=user, provider="my-provider", uid="1234")
        other = UserSocialAuth.get_social_auth("my-provider", "1234")
        assert other == user_social

    @pytest.mark.usefixtures("app")
    def test_get_social_auth_none(self):
        assert UserSocialAuth.get_social_auth("my-provider", "1234") is None

    @pytest.mark.usefixtures("app")
    def test_cleanup(self):
        Code(email="first@example.com").save()
        Code(email="second@example.com").save()
        code = Code(email="expire@example.com")
        code.save()
        code.timestamp -= timedelta(days=30)
        code.save()

        Partial(token="keep").save()
        partial = Partial(token="expire")
        partial.save()
        partial.timestamp -= timedelta(days=30)
        partial.save()

        clearsocial()

        assert 2 == len(QuerySet(select(Code)))
        assert 1 == len(QuerySet(select(Partial)))


class TestDefaultUser:
    @pytest.mark.usefixtures("app")
    def test_create_user_defaults(self):
        user = User.create_user("tester")
        assert user.username == "tester"
        assert user.email == ""
        assert user.password == ""
        assert user.is_active is True
        assert user.first_name == ""
        assert user.last_name == ""
        assert str(user) == "tester"
        assert user.is_authenticated is True
        assert user.has_usable_password() is False

    @pytest.mark.usefixtures("app")
    def test_create_user_email_password(self):
        user = User.create_user("tester", email="user@example.com", password="pwd")  # noqa: S106
        assert user.email == "user@example.com"
        assert user.has_usable_password() is True

    @pytest.mark.usefixtures("app")
    def test_create_user_extra_fields(self):
        user = User.create_user("tester", first_name="First", last_name="Last")
        assert user.first_name == "First"
        assert user.last_name == "Last"

    @pytest.mark.usefixtures("app")
    def test_create_user_unknown_field(self):
        with pytest.raises(TypeError):
            User.create_user("tester", not_a_column="nope")

    @pytest.mark.usefixtures("app")
    def test_save_returns_instance(self):
        user = User(username="saved")
        assert user.save() is user
        assert QuerySet(select(User).where(User.username == "saved")).first() is user

    @pytest.mark.usefixtures("app")
    def test_delete(self):
        user = User.create_user("gone")
        user.delete()
        assert len(QuerySet(select(User))) == 0


class TestUserSocialAuth:
    @pytest.fixture(autouse=True)
    def _user(self, app):
        self.user = User.create_user("randomtester", email="user@example.com")
        self.usa = UserSocialAuth.create_social_auth(user=self.user, provider="my-provider", uid="1234")

    def test_changed(self):
        self.user.email = eml = "test@example.com"
        UserSocialAuth.changed(user=self.user)
        db_eml = session.scalars(select(User).where(User.username == self.user.username)).first().email
        assert db_eml == eml

    def test_set_extra_data(self):
        self.usa.set_extra_data({"a": "b"})
        session.expire_all()
        db_data = UserSocialAuth.get_social_auth(self.usa.provider, self.usa.uid).extra_data
        assert db_data == {"a": "b"}

    def test_set_extra_data_unchanged(self):
        self.usa.set_extra_data({"a": "b"})
        with mock.patch.object(self.usa, "save") as save:
            self.usa.set_extra_data({"a": "b"})
        save.assert_not_called()
        with mock.patch.object(self.usa, "save") as save:
            self.usa.set_extra_data(None)
        save.assert_not_called()
        session.expire_all()
        assert UserSocialAuth.get_social_auth(self.usa.provider, self.usa.uid).extra_data == {"a": "b"}

    def test_disconnect(self):
        m = mock.Mock()
        UserSocialAuth.disconnect(m)
        assert m.method_calls == [mock.call.delete()]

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
        UserSocialAuth.create_user(username="testuser")

    def test_create_user_reraise(self):
        with pytest.raises(AuthAlreadyAssociated):
            UserSocialAuth.create_user(username=self.user.username, email=None)

    @mock.patch("social_flask.models.User.create_user", return_value=mock.Mock())
    @mock.patch("social_flask.storage.FlaskUserMixin.username_field", return_value="email")
    def test_create_user_custom_username(self, _username_field, create_user):
        UserSocialAuth.create_user(username=self.user.email)
        create_user.assert_called_once_with(email=self.user.email)

    @mock.patch("social_flask.models.User.create_user", side_effect=IntegrityError("stmt", None, Exception()))
    def test_create_user_existing(self, *_args):
        with pytest.raises(AuthAlreadyAssociated):
            UserSocialAuth.create_user(username=self.user.email)

    def test_get_user(self):
        assert UserSocialAuth.get_user(pk=self.user.id) == self.user
        assert UserSocialAuth.get_user(pk=123) is None

    def test_get_users_by_email(self, app):
        qs = UserSocialAuth.get_users_by_email(email=self.user.email)
        assert qs.count() == 1
        assert UserSocialAuth.get_users_by_email(email=self.user.email.upper()).count() == 1
        self.user.is_active = False
        self.user.save()
        qs = UserSocialAuth.get_users_by_email(email=self.user.email)
        assert qs.count() == 0
        app.config["SOCIAL_AUTH_ACTIVE_USERS_FILTER"] = {}
        with app.app_context():
            qs = UserSocialAuth.get_users_by_email(email=self.user.email)
            assert qs.count() == 1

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
        assert super(AbstractUserSocialAuth, usa).get_social_auth(provider=usa.provider, uid=usa.uid) == usa

    def test_get_social_auth_for_user(self):
        qs = UserSocialAuth.get_social_auth_for_user(user=self.user, provider=self.usa.provider, id=self.usa.id)
        assert qs.count() == 1

    def test_get_social_auth_for_user_lazy(self):
        qs = UserSocialAuth.get_social_auth_for_user(user=self.user)
        assert qs.count() == 1

    def test_create_social_auth(self):
        usa = UserSocialAuth.create_social_auth(user=self.user, provider="test", uid=1)
        assert usa.uid == "1"
        assert str(usa) == str(self.user)

    def test_create_social_auth_duplicate(self):
        with pytest.raises(AuthAlreadyAssociated):
            UserSocialAuth.create_social_auth(user=self.user, provider="my-provider", uid="1234")

    def test_association_exposes_user(self):
        assert self.usa.user is self.user
        assert list(self.user.social_auth) == [self.usa]

    def test_username_max_length(self):
        assert UserSocialAuth.username_max_length() == 150

    def test_allowed_to_disconnect(self):
        assert not UserSocialAuth.allowed_to_disconnect(self.user, self.usa.provider)
        assert UserSocialAuth.allowed_to_disconnect(self.user, "other-provider")
        assert not UserSocialAuth.allowed_to_disconnect(self.user, self.usa.provider, association_id=self.usa.id)
        other = UserSocialAuth.create_social_auth(user=self.user, provider="my-provider", uid="other-uid")
        assert UserSocialAuth.allowed_to_disconnect(self.user, self.usa.provider, association_id=self.usa.id)
        other.delete()
        self.user.password = "pwd"  # noqa: S105
        self.user.save()
        assert UserSocialAuth.allowed_to_disconnect(self.user, self.usa.provider)


@pytest.mark.usefixtures("app")
class TestNonce:
    def test_use(self):
        assert len(QuerySet(select(Nonce))) == 0
        assert Nonce.use(server_url="/", timestamp=1, salt="1")
        assert not Nonce.use(server_url="/", timestamp=1, salt="1")
        assert len(QuerySet(select(Nonce))) == 1

    def test_get_delete(self):
        Nonce.use(server_url="/", timestamp=1, salt="1")
        nonce = Nonce.get(server_url="/", salt="1")
        assert nonce is not None
        assert nonce.server_url == "/"
        assert nonce.salt == "1"
        Nonce.delete(nonce)
        assert len(QuerySet(select(Nonce))) == 0


@pytest.mark.usefixtures("app")
class TestAssociation:
    def test_store_get_remove(self):
        Association.store(
            server_url="/",
            association=mock.Mock(handle="a", secret=b"b", issued=1, lifetime=2, assoc_type="c"),
        )

        qs = Association.get(handle="a")
        assert qs.count() == 1
        assert qs[0].secret == "Yg==\n"

        Association.remove(ids_to_delete=[qs.first().id])
        assert len(QuerySet(select(Association))) == 0

    def test_store_updates_existing(self):
        Association.store(
            server_url="/",
            association=mock.Mock(handle="a", secret=b"b", issued=1, lifetime=2, assoc_type="c"),
        )
        Association.store(
            server_url="/",
            association=mock.Mock(handle="a", secret=b"c", issued=3, lifetime=4, assoc_type="c"),
        )
        assert len(QuerySet(select(Association))) == 1
        stored = Association.get(handle="a").first()
        assert stored.issued == 3
        assert stored.lifetime == 4


@pytest.mark.usefixtures("app")
class TestCode:
    def test_get_code(self):
        code1 = Code(email="test@example.com", code="abc")
        code1.save()
        code2 = Code.get_code(code="abc")
        assert code1 == code2
        assert Code.get_code(code="xyz") is None


@pytest.mark.usefixtures("app")
class TestPartial:
    def test_load_destroy(self):
        token_value = "x"
        p = Partial(token=token_value, backend="y", data={})
        p.save()
        assert Partial.load(token=token_value) == p
        assert Partial.load(token="y") is None

        Partial.destroy(token=token_value)
        assert len(QuerySet(select(Partial))) == 0

    def test_destroy_unknown_token(self):
        Partial.destroy(token="unknown")
        assert len(QuerySet(select(Partial))) == 0

    def test_data_defaults_to_mapping(self):
        p = Partial(token="t", backend="b")
        p.save()
        assert p.data == {}
        p.args = ["a"]
        p.kwargs = {"k": "v"}
        p.save()
        session.expire_all()
        assert Partial.load("t").data == {"args": ["a"], "kwargs": {"k": "v"}}


class TestFlaskStorage:
    def test_is_integrity_error(self):
        assert FlaskStorage.is_integrity_error(IntegrityError("statement", "params", ValueError()))
        assert not FlaskStorage.is_integrity_error(ValueError())

    def test_bound_models(self):
        assert FlaskStorage.user is UserSocialAuth
        assert FlaskStorage.nonce is Nonce
        assert FlaskStorage.association is Association
        assert FlaskStorage.code is Code
        assert FlaskStorage.partial is Partial


@pytest.mark.usefixtures("app")
class TestClearsocialCommand:
    def test_clearsocial_cli(self, app):
        Partial(token="keep").save()
        expired = Partial(token="expired")
        expired.save()
        expired.timestamp -= timedelta(days=30)
        expired.save()

        runner = app.test_cli_runner()
        result = runner.invoke(args=["clearsocial"])

        assert result.exit_code == 0
        assert len(QuerySet(select(Partial))) == 1

    def test_clearsocial_cli_age_option(self, app):
        expired = Partial(token="expired")
        expired.save()
        expired.timestamp -= timedelta(days=20)
        expired.save()

        runner = app.test_cli_runner()
        result = runner.invoke(args=["clearsocial", "--age", "10"])

        assert result.exit_code == 0
        assert len(QuerySet(select(Partial))) == 0


@pytest.mark.usefixtures("app")
class TestQuerySet:
    @pytest.fixture(autouse=True)
    def _users(self, app):
        for name in ("first", "second", "third"):
            User.create_user(name)
        self.qs = QuerySet(select(User))

    def test_len_count_iter(self):
        assert len(self.qs) == 3
        assert self.qs.count() == 3
        assert self.qs.exists() is True
        assert [str(user) for user in self.qs] == ["first", "second", "third"]

    def test_getitem(self):
        assert str(self.qs[0]) == "first"
        assert str(self.qs[-1]) == "third"
        assert [str(user) for user in self.qs[1:]] == ["second", "third"]
        with pytest.raises(IndexError):
            self.qs[3]

    def test_empty(self):
        qs = QuerySet(select(User).where(User.username == "missing"))
        assert len(qs) == 0
        assert qs.first() is None
        assert qs.exists() is False

    def test_delete(self):
        QuerySet(select(User).where(User.username == "first")).delete()
        assert len(self.qs) == 2

    def test_is_lazy(self):
        """The wrapper keeps the statement and only runs it when used."""
        assert self.qs.statement is not None
        assert isinstance(self.qs, Iterable)
