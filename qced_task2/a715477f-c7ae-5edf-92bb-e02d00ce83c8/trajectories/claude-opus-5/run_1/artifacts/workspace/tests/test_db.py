import os
from datetime import datetime, timedelta, timezone

import pytest
from sqlalchemy import select

from social_flask.db import QuerySet, session, utcnow
from social_flask.models import User
from social_flask.settings import get_setting, get_setting_default


class TestUtcnow:
    def test_is_naive_utc(self):
        now = utcnow()
        assert now.tzinfo is None
        assert abs(now - datetime.now(timezone.utc).replace(tzinfo=None)) < timedelta(seconds=5)


class TestSaveMixin:
    def test_save_returns_the_instance(self, app):  # noqa: ARG002
        user = User(username="test")
        assert user.save() is user
        assert user.id is not None

    def test_delete(self, app):  # noqa: ARG002
        user = User(username="test").save()
        user.delete()
        assert QuerySet(select(User)).count() == 0


class TestQuerySet:
    @pytest.fixture
    def users(self, app):  # noqa: ARG002
        return [User(username=f"user-{index}").save() for index in range(3)]

    def test_is_lazy(self, app):  # noqa: ARG002
        queryset = QuerySet(select(User))
        User(username="late").save()
        assert queryset.count() == 1

    def test_iteration(self, users):
        assert list(QuerySet(select(User).order_by(User.username))) == users

    def test_length_and_item(self, users):
        queryset = QuerySet(select(User).order_by(User.username))
        assert len(queryset) == 3
        assert queryset[0] == users[0]
        assert queryset[-1] == users[-1]

    def test_first_and_exists(self, users):
        queryset = QuerySet(select(User).order_by(User.username))
        assert queryset.first() == users[0]
        assert queryset.exists()

        empty = QuerySet(select(User).where(User.username == "missing"))
        assert empty.first() is None
        assert not empty.exists()
        assert empty.count() == 0

    def test_delete(self, users):
        QuerySet(select(User).where(User.username == users[0].username)).delete()
        assert QuerySet(select(User)).count() == 2


class TestSession:
    def test_works_without_application_context(self, app):  # noqa: ARG002
        """social-auth-core calls the storage outside of any context"""
        user = User(username="test").save()
        assert session.scalars(select(User)).all() == [user]


class TestSettings:
    def test_from_the_application_config(self, app):
        app.config["SOCIAL_AUTH_TEST"] = "value"
        with app.app_context():
            assert get_setting("SOCIAL_AUTH_TEST") == "value"

    def test_from_the_environment(self, monkeypatch):
        monkeypatch.setitem(os.environ, "SOCIAL_AUTH_TEST", "env-value")
        assert get_setting("SOCIAL_AUTH_TEST") == "env-value"

    def test_missing(self):
        with pytest.raises(KeyError):
            get_setting("SOCIAL_AUTH_MISSING")

    def test_default(self):
        assert get_setting_default("SOCIAL_AUTH_MISSING") is None
        assert get_setting_default("SOCIAL_AUTH_MISSING", "default") == "default"
