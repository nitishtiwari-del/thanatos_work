from unittest import mock

import pytest
from flask import Response
from social_core.utils import PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME
from werkzeug.datastructures import MultiDict

from social_flask.models import User
from social_flask.strategy import PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER
from social_flask.utils import load_backend, load_strategy

CONFIRMATION_PARAMETER = "partial_pipeline_confirm"


class LazyValue:
    """A value which is only rendered when it is used as text."""

    def __init__(self, value) -> None:
        self.value = value

    def __str__(self) -> str:
        return self.value


@pytest.fixture
def strategy(app):
    with app.test_request_context("/?x=1"):
        yield load_strategy()


def facebook_backend(strategy):
    return load_backend(strategy=strategy, name="facebook", redirect_uri="/")


class TestStrategy:
    def test_request_methods(self, app):
        with app.test_request_context("/?x=1"):
            strategy = load_strategy()
            assert strategy.request_port() == "80"
            assert strategy.request_path() == "/"
            assert strategy.request_host() == "localhost"
            assert strategy.request_is_secure() is False
            assert strategy.request_data() == MultiDict({"x": "1"})
            assert strategy.request_get() == MultiDict({"x": "1"})
            assert strategy.request_post() == MultiDict()

    def test_request_methods_post(self, app):
        with app.test_request_context("/?x=1", method="POST", data={"y": "2"}):
            strategy = load_strategy()
            assert strategy.request_data() == MultiDict({"x": "1", "y": "2"})
            assert strategy.request_data(merge=False) == MultiDict({"y": "2"})
            assert strategy.request_post() == MultiDict({"y": "2"})

    def test_request_data_post_overrides_query(self, app):
        with app.test_request_context("/?x=1", method="POST", data={"x": "2"}):
            data = load_strategy().request_data()

        assert data["x"] == "2"
        assert sorted(data.getlist("x")) == ["1", "2"]

    def test_request_methods_without_request(self, app):  # noqa: ARG002
        strategy = load_strategy()
        assert strategy.request is None
        assert strategy.request_data() == MultiDict()
        assert strategy.request_host() is None

    def test_build_absolute_uri(self, strategy):
        assert strategy.build_absolute_uri("/") == "http://localhost/"
        assert strategy.build_absolute_uri("/complete/facebook") == "http://localhost/complete/facebook"

    def test_build_absolute_uri_without_request(self, app):  # noqa: ARG002
        assert load_strategy().build_absolute_uri("/next") == "/next"

    def test_settings(self, app, strategy):
        app.config["LOGIN_ERROR_URL"] = "/"
        assert strategy.get_setting("LOGIN_ERROR_URL") == "/"

        app.config["LOGIN_ERROR_URL"] = LazyValue("/")
        assert strategy.get_setting("LOGIN_ERROR_URL") == "/"

    def test_settings_missing(self, strategy):
        with pytest.raises(KeyError):
            strategy.get_setting("MISSING_SETTING")

    def test_session_methods(self, strategy):
        strategy.session_set("k", "v")
        assert strategy.session_get("k") == "v"
        assert strategy.session_setdefault("k", "x") == "v"
        assert strategy.session_pop("k") == "v"
        assert strategy.session_get("k") is None

    def test_session_methods_without_request(self, app):  # noqa: ARG002
        strategy = load_strategy()
        assert strategy.session == {}
        strategy.session_set("k", "v")
        assert strategy.session_get("k") == "v"

    def test_random_string(self, strategy):
        rs1 = strategy.random_string()
        assert len(rs1) == 12
        assert rs1 != strategy.random_string()
        assert len(strategy.random_string(32)) == 32

    def test_session_value(self, app, strategy):  # noqa: ARG002
        user = User.create_user(username="test")

        val = strategy.to_session_value(val=user)
        assert val == {"pk": user.id, "ctype": "social_flask.models.User"}

        assert strategy.from_session_value(val=val) is user

    def test_session_value_passthrough(self, strategy):
        assert strategy.from_session_value("token") == "token"
        assert strategy.to_session_value("token") == "token"

    def test_session_value_flattens_request_data(self, app):
        with app.test_request_context("/complete/facebook?partial_token=external-token&verification_code=code"):
            strategy = load_strategy()
            val = strategy.to_session_value(strategy.request_data())

        assert val == {"partial_token": "external-token", "verification_code": "code"}

    def test_get_language(self, app, strategy):
        assert strategy.get_language() == "en-us"
        app.config["LANGUAGE_CODE"] = "cs"
        assert strategy.get_language() == "cs"

    def test_html(self, strategy):
        assert strategy.render_html(tpl="test.html") == "test"
        assert strategy.render_html(html="xoxo") == "xoxo"

        with pytest.raises(ValueError, match="Missing template or html parameters"):
            strategy.render_html()

        result = strategy.html(content="xoxo")
        assert isinstance(result, Response)
        assert result.get_data() == b"xoxo"
        assert result.mimetype == "text/html"

        ctx = {"x": 1}
        assert strategy.tpl.render_template(tpl="test.html", context=ctx) == "test"
        assert strategy.tpl.render_string(html="xoxo", context=ctx) == "xoxo"
        assert strategy.tpl.render_string(html="{{ x }}", context=ctx) == "1"

    def test_redirect(self, strategy):
        response = strategy.redirect("/next")
        assert response.status_code == 302
        assert response.headers["Location"] == "/next"

    def test_partial_pipeline_external_resume_confirmation(self, app):
        with app.test_request_context("/complete/facebook?partial_token=external-token&verification_code=code"):
            strategy = load_strategy()
            backend = facebook_backend(strategy)

            response = strategy.partial_pipeline_external_resume_confirmation(
                backend, mock.Mock(), strategy.request_data()
            )

            assert isinstance(response, Response)
            nonce = strategy.session_get(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME)
            assert nonce
            assert len(nonce) == 32
            content = response.get_data(as_text=True)

        assert 'action="/complete/facebook"' in content
        assert f'name="{CONFIRMATION_PARAMETER}"' in content
        assert f'name="{PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER}"' in content
        assert f'value="{nonce}"' in content
        assert 'value="1"' in content
        assert "partial_token" not in content
        assert "verification_code" not in content

    def test_partial_pipeline_external_resume_confirmation_uses_custom_parameter(self, app):
        app.config["SOCIAL_AUTH_PARTIAL_PIPELINE_EXTERNAL_RESUME_CONFIRMATION_PARAMETER"] = "continue_auth"
        with app.test_request_context("/complete/facebook"):
            strategy = load_strategy()
            response = strategy.partial_pipeline_external_resume_confirmation(
                facebook_backend(strategy), mock.Mock(), strategy.request_data()
            )
            content = response.get_data(as_text=True)

        assert 'name="continue_auth"' in content
        assert f'name="{CONFIRMATION_PARAMETER}"' not in content
        assert f'name="{PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER}"' in content

    def test_partial_pipeline_external_resume_confirmed(self, app):
        data = {
            CONFIRMATION_PARAMETER: "1",
            PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "nonce",
        }
        with app.test_request_context("/complete/facebook", method="POST", data=data):
            strategy = load_strategy()
            strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

            assert strategy.partial_pipeline_external_resume_confirmed(
                facebook_backend(strategy), strategy.request_data()
            )

    def test_partial_pipeline_external_resume_confirmed_uses_custom_parameter(self, app):
        app.config["SOCIAL_AUTH_PARTIAL_PIPELINE_EXTERNAL_RESUME_CONFIRMATION_PARAMETER"] = "continue_auth"
        data = {
            "continue_auth": "1",
            PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "nonce",
        }
        with app.test_request_context("/complete/facebook", method="POST", data=data):
            strategy = load_strategy()
            strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

            assert strategy.partial_pipeline_external_resume_confirmed(
                facebook_backend(strategy), strategy.request_data()
            )

    def test_partial_pipeline_external_resume_confirmation_without_request(self, app):  # noqa: ARG002
        strategy = load_strategy()

        assert strategy.partial_pipeline_external_resume_confirmation(facebook_backend(strategy), mock.Mock(), {}) is None

    def test_partial_pipeline_external_resume_confirmed_without_request(self, app):  # noqa: ARG002
        strategy = load_strategy()
        strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

        assert not strategy.partial_pipeline_external_resume_confirmed(
            facebook_backend(strategy),
            {
                CONFIRMATION_PARAMETER: "1",
                PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "nonce",
            },
        )

    def test_partial_pipeline_external_resume_confirmation_rejects_get(self, strategy):
        strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

        assert not strategy.partial_pipeline_external_resume_confirmed(
            facebook_backend(strategy), strategy.request_data()
        )

    @pytest.mark.parametrize(
        "data",
        [
            {PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "nonce"},
            {CONFIRMATION_PARAMETER: "1"},
            {
                CONFIRMATION_PARAMETER: "1",
                PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "wrong",
            },
        ],
        ids=["missing-parameter", "missing-nonce", "wrong-nonce"],
    )
    def test_partial_pipeline_external_resume_confirmation_rejects(self, app, data):
        with app.test_request_context("/complete/facebook", method="POST", data=data):
            strategy = load_strategy()
            strategy.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, "nonce")

            assert not strategy.partial_pipeline_external_resume_confirmed(
                facebook_backend(strategy), strategy.request_data()
            )

    def test_authenticate(self, strategy):
        backend = facebook_backend(strategy)
        user = mock.Mock()
        with mock.patch("social_core.backends.base.BaseAuth.pipeline", return_value=user):
            result = strategy.authenticate(backend=backend, response=mock.Mock())

        assert result == user
        assert result.backend == "social_core.backends.facebook.FacebookOAuth2"

    def test_authenticate_uses_strategy_request(self, strategy):
        backend = facebook_backend(strategy)
        with mock.patch("social_core.backends.base.BaseAuth.pipeline", return_value=mock.Mock()) as pipeline:
            strategy.authenticate(
                backend=backend,
                response=mock.Mock(),
                request=MultiDict({"partial_token": "token"}),
            )

        assert pipeline.call_args.kwargs["request"] is strategy.request

    def test_clean_authenticate_args(self, strategy):
        args, kwargs = strategy.clean_authenticate_args(strategy.request)
        assert args == ()
        assert kwargs == {"request": strategy.request}

    def test_clean_authenticate_args_none(self, strategy):
        # When called from continue_pipeline(), request is None. Issue #222
        args, kwargs = strategy.clean_authenticate_args(None)
        assert args == ()
        assert kwargs == {"request": None}

    def test_session_creation_without_request(self, app):  # noqa: ARG002
        strategy = load_strategy()
        assert strategy.request is None
        assert strategy.session is not None
