"""Shared fixtures for the Social Auth Flask tests.

Some behaviours of the Django binding have no analogue here and are therefore
not covered any more: the admin site, the shipped migration graph, the
middleware object protocol (exceptions are translated by an error handler
instead) and the server side session store used by ``restore_session``.
"""

from __future__ import annotations

import secrets

import pytest
from flask import Flask
from sqlalchemy import create_engine, func, select
from sqlalchemy.pool import StaticPool

import social_flask
from social_flask.db import session
from social_flask.models import User
from social_flask.views import SESSION_USER_KEY


def count(model) -> int:
    """Return the number of stored rows for the given model."""
    return session.scalar(select(func.count()).select_from(model)) or 0


@pytest.fixture
def engine():
    # A single in-memory connection shared by the scoped session.
    engine = create_engine(
        "sqlite://",
        connect_args={"check_same_thread": False},
        poolclass=StaticPool,
    )
    yield engine
    engine.dispose()


@pytest.fixture
def app(engine):
    app = Flask(__name__, template_folder="templates")
    app.config.update(
        TESTING=True,
        SECRET_KEY=secrets.token_hex(16),
        AUTHENTICATION_BACKENDS=["social_core.backends.facebook.FacebookOAuth2"],
        SOCIAL_AUTH_LOGIN_REDIRECT_URL="/accounts/profile/",
        SOCIAL_AUTH_FACEBOOK_KEY="1",
        SOCIAL_AUTH_FACEBOOK_SECRET="2",
    )
    social_flask.init_app(app, engine)
    yield app
    session.remove()


@pytest.fixture
def client(app):
    client = app.test_client()
    with client.session_transaction() as flask_session:
        flask_session["facebook_state"] = "1"
    return client


@pytest.fixture
def user(app):  # noqa: ARG001  (the application creates the schema)
    return User.create_user(username="randomtester", email="user@example.com")


@pytest.fixture
def login(client):
    """Return a callable logging the given user in on the test client."""

    def do_login(user) -> None:
        with client.session_transaction() as flask_session:
            flask_session[SESSION_USER_KEY] = str(user.id)

    return do_login
