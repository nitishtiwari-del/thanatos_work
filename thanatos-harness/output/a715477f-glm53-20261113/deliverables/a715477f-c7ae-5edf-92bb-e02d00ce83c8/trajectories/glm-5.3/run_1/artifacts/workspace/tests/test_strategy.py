"""Tests for the Flask strategy."""

from __future__ import annotations

from unittest import mock

import pytest
from flask import session as flask_session
from social_core.utils import PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME
from werkzeug.datastructures import MultiDict

from social_flask.strategy import PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER
from social_flask.utils import load_backend, load_strategy


@pytest.fixture
def strategy(app):
    with app.test_request_context("/?x=1"):
        yield load_strategy()


def test_request_methods(strategy):
    assert strategy.request_port() == "80"
    assert strategy.request_path() == "/"
    assert strategy.request_host() == "localhost"
    assert strategy.request_is_secure() is False
    assert strategy.request_data() == MultiDict([("x", "1")])
    assert strategy.request_get() == MultiDict([("x", "1")])
    assert strategy.request_post() == MultiDict()
    assert strategy.request_data(merge=False) == MultiDict([("x", "1")])


def test_request_data_merges_query_first(app):
    with app.test_request_context("/?x=1&shared=q", method="POST", data={"y": "2", "shared": "f"}):
        strategy = load_strategy()
        data = strategy.request_data()
        assert data.getlist("shared") == ["q", "f"]
        assert data.get("shared") == "q"
        assert data.get("x") == "1"
        assert data.get("y") == "2"
        assert strategy.request_data(merge=False).get("y") == "2"


def test_build_absolute_uri(strategy):
    assert strategy.build_absolute_uri("/") == "http://localhost/"
    assert strategy.build_absolute_uri() == "http://localhost/"
    assert strategy.build_absolute_uri("/foo") == "http://localhost/foo"


def test_build_absolute_uri_without_request():
    strategy = load_strategy()
    assert strategy.build_absolute_uri("/foo") == "/foo"


def test_settings(app, strategy):
    app.config["LOGIN_ERROR_URL"] = "/"
    assert strategy.get_setting("LOGIN_ERROR_URL") == "/"
    app.config["LOGIN_ERROR_URL"] = lambda: "/lazy"
    assert strategy.get_setting("LOGIN_ERROR_URL") == "/lazy"
    with pytest.raises(KeyError):
        strategy.get_setting("NOT_CONFIGURED_ANYWHERE")


def test_settings_without_app_context():
    strategy = load_strategy()
    with pytest.raises(KeyError):
        strategy.get_setting("NOT_CONFIGURED_ANYWHERE")


def test_session_methods(strategy):
    strategy.session_set("k", "v")
    assert strategy.session_get("k") == "v"
    assert strategy.session_setdefault("k", "x") == "v"
    assert strategy.session_pop("k") == "v"
    assert strategy.session is flask_session


def test_session_methods_without_request():
    strategy = load_strategy()
    strategy.session_set("k", "v")
    assert strategy.session_get("k") == "v"
    assert strategy.session_setdefault("k", "x") == "v"
    assert strategy.session_pop("k") == "v"
    assert isinstance(strategy.session, dict)


def test_random_string(strategy):
    rs1 = strategy.random_string()
    assert len(rs1) == 12
    assert rs1 != strategy.random_string()
    assert len(strategy.random_string(32)) == 32


def test_session_value(app, strategy):
    from social_flask.models import User

    user = User.create_user("test")
    val = strategy.to_session_value(val=user)
    assert val == {"pk": user.id, "ctype": "social_flask.models.User"}

    instance = strategy.from_session_value(val=val)
    assert instance == user


def test_session_value_other_values_round_trip(strategy):
    val = {"a": 1}
    assert strategy.to_session_value(val) == val
    assert strategy.from_session_value(val) == val


def test_session_value_flattens_request_data(app):
    with app.test_request_context(
        "/complete/facebook/",
        query_string={"partial_token": "external-token", "verification_code": "code"},
    ):
        strategy = load_strategy()

        val = strategy.to_session_value(strategy.request_data())

        assert val == {"partial_token": "external-token", "verification_code": "code"}


def test_get_language(strategy):
    assert strategy.get_language() == "en-us"


def test_html(strategy):
    result = strategy.render_html(tpl="test.html")
    assert result == "test"

    result = strategy.render_html(html="xoxo")
    assert result == "xoxo"

    with pytest.raises(ValueError, match="Missing template or html parameters"):
        strategy.render_html()

    result = strategy.html(content="xoxo")
    assert result.mimetype == "text/html"
    assert result.get_data() == b"xoxo"

    ctx = {"x": 1}
    result = strategy.tpl.render_template(tpl="test.html", context=ctx)
    assert result == "test"

    result = strategy.tpl.render_string(html="xoxo", context=ctx)
    assert result == "xoxo"


def test_partial_pipeline_external_resume_confirmation(app):
    with app.test_request_context(
        "/complete/facebook/",
        query_string={"partial_token": "external-token", "verification_code": "code"},
    ):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")

        response = strategy.partial_pipeline_external_resume_confirmation(backend, mock.Mock(), strategy.request_data())

        assert response.status_code == 200
        nonce = strategy.session_get(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME)
        assert nonce
        content = response.get_data(as_text=True)
        assert 'action="/complete/facebook/"' in content
        assert 'name="partial_pipeline_confirm"' in content
        assert f'name="{PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER}"' in content
        assert f'value="{nonce}"' in content
        assert "partial_token" not in content
        assert "verification_code" not in content
        assert len(nonce) == 32


def test_partial_pipeline_external_resume_confirmation_uses_custom_parameter(app):
    with app.test_request_context("/complete/facebook/"):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")

        app.config["SOCIAL_AUTH_PARTIAL_PIPELINE_EXTERNAL_RESUME_CONFIRMATION_PARAMETER"] = "continue_auth"
        response = strategy.partial_pipeline_external_resume_confirmation(
            backend, mock.Mock(), strategy.request_data()
        )

        content = response.get_data(as_text=True)
        assert 'name="continue_auth"' in content
        assert 'name="partial_pipeline_confirm"' not in content
        assert f'name="{PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER}"' in content


def test_partial_pipeline_external_resume_confirmed(app):
    with app.test_request_context(
        "/complete/facebook/",
        method="POST",
        data={"partial_pipeline_confirm": "1", PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "nonce"},
    ):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

        assert strategy.partial_pipeline_external_resume_confirmed(backend, strategy.request_data())


def test_partial_pipeline_external_resume_confirmed_uses_custom_parameter(app):
    with app.test_request_context(
        "/complete/facebook/",
        method="POST",
        data={"continue_auth": "1", PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "nonce"},
    ):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

        app.config["SOCIAL_AUTH_PARTIAL_PIPELINE_EXTERNAL_RESUME_CONFIRMATION_PARAMETER"] = "continue_auth"
        assert strategy.partial_pipeline_external_resume_confirmed(backend, strategy.request_data())


def test_partial_pipeline_external_resume_confirmation_without_request():
    strategy = load_strategy()
    backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")

    assert strategy.partial_pipeline_external_resume_confirmation(backend, mock.Mock(), {}) is None


def test_partial_pipeline_external_resume_confirmed_without_request():
    strategy = load_strategy()
    backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
    strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

    assert not strategy.partial_pipeline_external_resume_confirmed(
        backend,
        {"partial_pipeline_confirm": "1", PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "nonce"},
    )


def test_partial_pipeline_external_resume_confirmation_rejects_get(app, strategy):
    backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
    strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

    assert not strategy.partial_pipeline_external_resume_confirmed(backend, strategy.request_data())


def test_partial_pipeline_external_resume_confirmation_rejects_missing_parameter(app):
    with app.test_request_context(
        "/complete/facebook/",
        method="POST",
        data={PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "nonce"},
    ):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

        assert not strategy.partial_pipeline_external_resume_confirmed(backend, strategy.request_data())


def test_partial_pipeline_external_resume_confirmation_rejects_missing_nonce(app):
    with app.test_request_context(
        "/complete/facebook/",
        method="POST",
        data={"partial_pipeline_confirm": "1"},
    ):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

        assert not strategy.partial_pipeline_external_resume_confirmed(backend, strategy.request_data())


def test_partial_pipeline_external_resume_confirmation_rejects_wrong_nonce(app):
    with app.test_request_context(
        "/complete/facebook/",
        method="POST",
        data={"partial_pipeline_confirm": "1", PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "wrong"},
    ):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

        assert not strategy.partial_pipeline_external_resume_confirmed(backend, strategy.request_data())


def test_authenticate(strategy):
    backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
    user = mock.Mock()
    with mock.patch("social_core.backends.base.BaseAuth.pipeline", return_value=user):
        result = strategy.authenticate(backend=backend, response=mock.Mock())
        assert result == user
        assert result.backend == "social_core.backends.facebook.FacebookOAuth2"


def test_authenticate_uses_caller_request(strategy):
    backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
    user = mock.Mock()
    with mock.patch("social_core.backends.base.BaseAuth.pipeline", return_value=user) as pipeline:
        strategy.authenticate(
            backend=backend,
            response=mock.Mock(),
            request=MultiDict([("partial_token", "token")]),
        )

    assert pipeline.call_args.kwargs["request"] == MultiDict([("partial_token", "token")])


def test_clean_authenticate_args(strategy):
    args, kwargs = strategy.clean_authenticate_args()
    assert args == ()
    assert kwargs["request"] is strategy.request


def test_clean_authenticate_args_none():
    strategy = load_strategy()
    args, kwargs = strategy.clean_authenticate_args()
    assert args == ()
    assert kwargs == {"request": None}


def test_session_creation_without_request():
    strategy = load_strategy()
    assert strategy.request is None
    assert strategy.session is not None


def test_load_strategy_falls_back_to_ambient_request(app):
    with app.test_request_context("/"):
        strategy = load_strategy()
        assert strategy.request is not None
        assert strategy.request.path == "/"


def test_session_id_is_none_without_request():
    strategy = load_strategy()
    assert strategy.get_session_id() is None
