"""Shared fixtures for the Flask binding test suite.

The suite runs on plain pytest: an in-memory SQLite engine per test, a fresh
Flask application wired through ``social_flask.init_app`` and a scoped
session that is discarded after every test.
"""

from __future__ import annotations

import pytest
from flask import Flask
from sqlalchemy import create_engine
from sqlalchemy.pool import StaticPool

from social_flask import init_app
from social_flask.db import session


@pytest.fixture(autouse=True)
def _session_cleanup():
    """Start every test with an empty scoped session."""
    session.remove()
    yield
    session.remove()


@pytest.fixture
def engine():
    """A private in-memory SQLite engine for a single test.

    The session is released before the engine is disposed, otherwise the
    session would still hold a connection to a closed database.
    """
    engine = create_engine(
        "sqlite://",
        connect_args={"check_same_thread": False},
        poolclass=StaticPool,
    )
    yield engine
    session.remove()
    engine.dispose()


@pytest.fixture
def app(engine):
    """A Flask application with the binding wired in."""
    app = Flask(__name__, template_folder="templates")
    app.config.update(
        TESTING=True,
        SECRET_KEY="test-secret-key",
        AUTHENTICATION_BACKENDS=["social_core.backends.facebook.FacebookOAuth2"],
        SOCIAL_AUTH_FACEBOOK_KEY="1",
        SOCIAL_AUTH_FACEBOOK_SECRET="2",
        LOGIN_REDIRECT_URL="/accounts/profile/",
    )
    init_app(app, engine)
    return app


@pytest.fixture
def client(app):
    """A test client for the wired application."""
    return app.test_client()


@pytest.fixture
def logged_in_user(app):
    """A user with a usable password, logged into a fresh test client."""
    from social_flask.models import User
    from social_flask.views import SESSION_USER_KEY

    user = User.create_user("test", password="pwd")
    client = app.test_client()
    with client.session_transaction() as flask_session:
        flask_session[SESSION_USER_KEY] = str(user.id)
    return user, client
