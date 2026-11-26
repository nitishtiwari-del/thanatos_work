"""Tests for the Social Auth blueprint."""

from __future__ import annotations

from unittest import mock
from urllib.parse import urlparse

import pytest
from flask import g
from flask import session as flask_session
from sqlalchemy import select
from werkzeug.exceptions import NotFound

from social_flask.db import QuerySet
from social_flask.models import User, UserSocialAuth
from social_flask.views import (
    SESSION_USER_KEY,
    get_current_user,
    get_session_timeout,
    login_user,
    set_session_expiry,
    social_auth,
)


@pytest.fixture(autouse=True)
def _facebook_state(client):
    with client.session_transaction() as flask_session:
        flask_session["facebook_state"] = "1"


class TestBlueprint:
    def test_blueprint_attributes(self):
        assert social_auth.name == "social"
        assert social_auth.template_folder == "templates"

    def test_url_rules(self, app):
        rules = {rule.rule: rule.endpoint for rule in app.url_map.iter_rules() if rule.endpoint.startswith("social.")}
        assert rules == {
            "/login/<string:backend>": "social.begin",
            "/complete/<string:backend>": "social.complete",
            "/disconnect/<string:backend>": "social.disconnect",
            "/disconnect/<string:backend>/<int:association_id>": "social.disconnect_individual",
        }

    def test_url_prefix(self, engine):
        from flask import Flask

        from social_flask import init_app

        app = Flask(__name__)
        app.config["SECRET_KEY"] = "test-secret-key"
        init_app(app, engine, url_prefix="/auth")
        rules = sorted(rule.rule for rule in app.url_map.iter_rules() if rule.endpoint.startswith("social."))
        assert rules == [
            "/auth/complete/<string:backend>",
            "/auth/disconnect/<string:backend>",
            "/auth/disconnect/<string:backend>/<int:association_id>",
            "/auth/login/<string:backend>",
        ]


class TestViews:
    def test_begin_view(self, client):
        response = client.post("/login/facebook")
        assert response.status_code == 302
        assert response.headers["Location"].startswith("https://www.facebook.com/")

        response = client.post("/login/blabla")
        assert response.status_code == 404

    def test_begin_view_requires_post(self, client):
        response = client.get("/login/facebook")
        assert response.status_code == 405

    @mock.patch("social_core.backends.base.BaseAuth.request")
    def test_complete(self, mock_request, client):
        mock_request.return_value.json.return_value = {"access_token": "123"}
        with mock.patch(
            "social_flask.views.set_session_expiry",
            side_effect=[OverflowError, None],
        ):
            response = client.get("/complete/facebook?code=2&state=1")
            assert response.status_code == 302
            assert response.headers["Location"] == "/accounts/profile/"

    @mock.patch("social_core.backends.base.BaseAuth.request")
    def test_complete_logs_user_in(self, mock_request, client):
        mock_request.return_value.json.return_value = {"access_token": "123"}
        response = client.get("/complete/facebook?code=2&state=1")
        assert response.status_code == 302
        with client.session_transaction() as flask_session:
            assert SESSION_USER_KEY in flask_session
        assert len(QuerySet(select(User))) == 1
        assert len(QuerySet(select(UserSocialAuth))) == 1

    @mock.patch("social_core.backends.base.BaseAuth.request")
    def test_disconnect(self, _mock_request, logged_in_user):
        user, client = logged_in_user
        UserSocialAuth.create_social_auth(user=user, provider="facebook", uid="some-mock-facebook-uid")

        response = client.post("/disconnect/facebook")
        assert response.status_code == 302
        assert response.headers["Location"] == "http://localhost/accounts/profile/"
        assert len(QuerySet(select(UserSocialAuth))) == 0

    @mock.patch("social_core.backends.base.BaseAuth.request")
    def test_disconnect_individual(self, _mock_request, logged_in_user):
        user, client = logged_in_user
        social = UserSocialAuth.create_social_auth(user=user, provider="facebook", uid="some-mock-facebook-uid")

        response = client.post(f"/disconnect/facebook/{social.id}")
        assert response.status_code == 302
        assert len(QuerySet(select(UserSocialAuth))) == 0

    def test_disconnect_requires_login(self, client):
        response = client.post("/disconnect/facebook")
        assert response.status_code == 401

    def test_disconnect_requires_post(self, client):
        response = client.get("/disconnect/facebook")
        assert response.status_code == 405


class TestLoginHelpers:
    def test_login_user_round_trip(self, app):
        user = User.create_user("tester")
        with app.test_request_context():
            login_user(user)
            # the user's primary key is stored as text in the session
            assert flask_session[SESSION_USER_KEY] == str(user.id)
            assert get_current_user() == user

    def test_get_current_user_without_session(self, app):
        with app.test_request_context():
            assert get_current_user() is None

    def test_get_current_user_drops_stale_key(self, app):
        with app.test_request_context():
            flask_session[SESSION_USER_KEY] = "12345"
            assert get_current_user() is None
            assert SESSION_USER_KEY not in flask_session

    def test_set_session_expiry_none(self, app):
        with app.test_request_context():
            set_session_expiry(None)
            assert flask_session.permanent is False

    def test_set_session_expiry_number(self, app):
        from datetime import timedelta

        with app.test_request_context():
            set_session_expiry(60)
            assert flask_session.permanent is True
            assert app.config["PERMANENT_SESSION_LIFETIME"] == timedelta(seconds=60)


class TestGetSessionTimeout:
    """Ensure that the branching logic of get_session_timeout behaves as expected."""

    @pytest.fixture(autouse=True)
    def _social_user(self):
        self.social_user = mock.MagicMock()
        self.social_user.expiration_datetime.return_value = None

    def set_user_expiration(self, seconds):
        self.social_user.expiration_datetime.return_value = mock.MagicMock(
            total_seconds=mock.MagicMock(return_value=seconds),
        )

    def test_expiration_disabled_no_max(self):
        self.set_user_expiration(60)
        expiration_length = get_session_timeout(self.social_user, enable_session_expiration=False)
        assert expiration_length is None

    def test_expiration_disabled_with_max(self):
        expiration_length = get_session_timeout(self.social_user, enable_session_expiration=False, max_session_length=60)
        assert expiration_length == 60

    def test_expiration_disabled_with_zero_max(self):
        expiration_length = get_session_timeout(self.social_user, enable_session_expiration=False, max_session_length=0)
        assert expiration_length == 0

    def test_user_has_session_length_no_max(self):
        self.set_user_expiration(60)
        expiration_length = get_session_timeout(self.social_user, enable_session_expiration=True)
        assert expiration_length == 60

    def test_user_has_session_length_larger_max(self):
        self.set_user_expiration(60)
        expiration_length = get_session_timeout(self.social_user, enable_session_expiration=True, max_session_length=90)
        assert expiration_length == 60

    def test_user_has_session_length_smaller_max(self):
        self.set_user_expiration(60)
        expiration_length = get_session_timeout(self.social_user, enable_session_expiration=True, max_session_length=30)
        assert expiration_length == 30

    def test_user_has_no_session_length_with_max(self):
        expiration_length = get_session_timeout(self.social_user, enable_session_expiration=True, max_session_length=60)
        assert expiration_length == 60

    def test_user_has_no_session_length_no_max(self):
        expiration_length = get_session_timeout(self.social_user, enable_session_expiration=True)
        assert expiration_length is None


class TestPsaDecorator:
    def test_publishes_strategy_and_backend_on_g(self, app):
        """psa publishes the strategy and the backend on flask.g"""
        from social_flask.utils import psa

        seen = {}

        @psa()
        def view(backend):
            seen["social_strategy"] = g.social_strategy
            seen["strategy"] = g.strategy
            seen["backend"] = g.backend
            seen["backend_name"] = backend
            return "ok"

        with app.test_request_context("/complete/facebook"):
            assert view("facebook") == "ok"

        assert seen["backend_name"] == "facebook"
        assert seen["social_strategy"] is seen["strategy"]
        assert seen["backend"].name == "facebook"
        assert seen["backend"].strategy is seen["social_strategy"]

    def test_unknown_backend_is_not_found(self, app):
        from social_flask.utils import psa

        @psa()
        def view(backend):
            return "ok"

        with app.test_request_context("/complete/not-a-backend"), pytest.raises(NotFound):
            view("not-a-backend")

    def test_redirect_uri_endpoint_is_resolved(self, app):
        from social_flask.utils import psa

        seen = {}

        @psa("social.complete")
        def view(backend):
            seen["redirect_uri"] = g.backend.redirect_uri
            return "ok"

        with app.test_request_context("/login/facebook"):
            view("facebook")
        # psa resolves the endpoint name into a path; the backend itself
        # absolutizes it through the strategy
        assert urlparse(seen["redirect_uri"]).path == "/complete/facebook"

    def test_redirect_uri_is_not_resolved_when_it_is_a_path(self, app):
        from social_flask.utils import psa

        seen = {}

        @psa("/custom/complete")
        def view(backend):
            seen["redirect_uri"] = g.backend.redirect_uri
            return "ok"

        with app.test_request_context("/login/facebook"):
            view("facebook")
        assert urlparse(seen["redirect_uri"]).path == "/custom/complete"

    def test_explicit_strategy_is_used(self, app):
        from social_flask.utils import psa

        sentinel = mock.Mock(name="strategy")
        seen = {}

        @psa(load_strategy=lambda: sentinel)
        def view(backend):
            seen["strategy"] = g.social_strategy
            return "ok"

        with app.test_request_context("/login/facebook"):
            view("facebook")
        assert seen["strategy"] is sentinel


class TestInitApp:
    def test_default_strategy_is_installed(self, app):
        """init_app installs a strategy so backends can be built with no arguments"""
        from social_core.backends.facebook import FacebookOAuth2
        from social_core.registry import REGISTRY

        assert REGISTRY.default_strategy is not None
        backend = FacebookOAuth2()
        assert backend.strategy is REGISTRY.default_strategy

    def test_engine_recorded_on_extensions(self, app, engine):
        assert app.extensions["social_flask_engine"] is engine

    def test_context_processors_registered(self, app):
        registered = {func.__name__ for func in app.template_context_processors[None]}
        assert "backends" in registered
        assert "login_redirect" in registered

    def test_cli_command_registered(self, app):
        assert "clearsocial" in app.cli.commands

    def test_default_strategy_works_outside_a_request(self, app):
        """The installed default strategy has no request to work with, so
        backends can be built with no arguments."""
        from social_core.backends.facebook import FacebookOAuth2

        backend = FacebookOAuth2()
        assert backend.strategy.request is None
        assert backend.strategy.request_data() == {}

    def test_exception_handler_engaged_for_social_auth_errors(self, app, client):
        """A Social Auth exception raised in a view is handled by the handler
        registered by init_app: it turns into a redirect when a login-error
        URL is configured."""
        from social_core.exceptions import AuthCanceled

        from social_flask.utils import psa

        app.config["SOCIAL_AUTH_LOGIN_ERROR_URL"] = "/login-error"

        @app.route("/boom/<string:backend>")
        @psa()
        def boom(backend):
            raise AuthCanceled(g.backend)

        response = client.get("/boom/facebook")
        assert response.status_code == 302
        assert response.headers["Location"] == "/login-error"
