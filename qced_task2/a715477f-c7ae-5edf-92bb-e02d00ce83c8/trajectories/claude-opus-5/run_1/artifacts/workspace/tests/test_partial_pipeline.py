"""End to end tests of the resumed partial pipeline."""

import re
from unittest import mock

import pytest
from social_core.pipeline.partial import partial_step
from sqlalchemy import select

from social_flask.db import QuerySet
from social_flask.models import Partial, User, UserSocialAuth
from social_flask.strategy import PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER

from .conftest import count

CONFIRMATION_PARAMETER = "partial_pipeline_confirm"
HALT_URL = "/check-your-mail"
ERROR_URL = "/login-error"


@partial_step(save_to_session=True, allow_external_resume=True)
def confirm_externally(strategy, backend, *args, **kwargs):
    """Halt the pipeline once, waiting for the flow to be resumed."""
    if strategy.session_pop("awaiting_confirmation"):
        return None
    strategy.session_set("awaiting_confirmation", True)
    return strategy.redirect(HALT_URL)


@partial_step(save_to_session=True)
def halt_once(strategy, backend, *args, **kwargs):
    """Halt the pipeline once, resumed by the session token alone."""
    if strategy.session_pop("halted"):
        return None
    strategy.session_set("halted", True)
    return strategy.redirect(HALT_URL)


def build_pipeline(step: str) -> list[str]:
    return [
        "social_core.pipeline.social_auth.social_details",
        "social_core.pipeline.social_auth.social_uid",
        "social_core.pipeline.social_auth.social_user",
        "social_core.pipeline.user.get_username",
        step,
        "social_core.pipeline.user.create_user",
        "social_core.pipeline.social_auth.associate_user",
        "social_core.pipeline.social_auth.load_extra_data",
        "social_core.pipeline.user.user_details",
    ]


PIPELINE = build_pipeline("tests.test_partial_pipeline.confirm_externally")
SESSION_PIPELINE = build_pipeline("tests.test_partial_pipeline.halt_once")

USER_DATA = {
    "access_token": "123",
    "id": "1234",
    "email": "user@example.com",
    "name": "Test User",
}


@pytest.fixture
def partial_app(app):
    app.config.update(
        SOCIAL_AUTH_PIPELINE=PIPELINE,
        SOCIAL_AUTH_LOGIN_ERROR_URL=ERROR_URL,
    )
    return app


@pytest.fixture
def _facebook_response():
    with mock.patch("social_core.backends.base.BaseAuth.request") as request:
        request.return_value.json.return_value = USER_DATA
        yield


def read_nonce(content: str) -> str:
    match = re.search(
        rf'name="{PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER}" value="([^"]+)"',
        content,
    )
    assert match is not None
    return match.group(1)


@pytest.mark.usefixtures("_facebook_response", "partial_app")
class TestExternalResume:
    @pytest.fixture
    def halted(self, client):
        """Halt the pipeline on the externally resumable step."""
        response = client.get("/complete/facebook?code=2&state=1")

        assert response.headers["Location"] == HALT_URL
        assert count(User) == 0
        assert count(Partial) == 1
        return QuerySet(select(Partial)).first()

    def test_resume_asks_for_confirmation(self, client, halted):
        response = client.get(f"/complete/facebook?partial_token={halted.token}&verification_code=code")
        content = response.get_data(as_text=True)

        assert response.status_code == 200
        # The data of the resume link is not echoed back into the page
        assert halted.token not in content
        assert "verification_code" not in content
        assert read_nonce(content)
        # The pipeline is still halted
        assert count(User) == 0
        assert count(Partial) == 1

    def test_confirmation_resumes_the_pipeline(self, client, halted):
        content = client.get(f"/complete/facebook?partial_token={halted.token}").get_data(as_text=True)

        response = client.post(
            "/complete/facebook",
            data={
                CONFIRMATION_PARAMETER: "1",
                PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: read_nonce(content),
            },
        )

        assert response.status_code == 302
        assert response.headers["Location"] == "/accounts/profile/"
        assert count(User) == 1
        assert count(Partial) == 0

    def test_confirmation_with_a_wrong_nonce_is_rejected(self, client, halted):
        client.get(f"/complete/facebook?partial_token={halted.token}")

        response = client.post(
            "/complete/facebook",
            data={
                CONFIRMATION_PARAMETER: "1",
                PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: "wrong",
            },
        )

        assert response.status_code == 302
        assert response.headers["Location"] == ERROR_URL
        assert count(User) == 0
        assert count(Partial) == 1

    def test_unconfirmed_resume_is_rejected(self, client, halted):
        client.get(f"/complete/facebook?partial_token={halted.token}")

        # The confirmation parameter alone is not enough
        response = client.post("/complete/facebook", data={CONFIRMATION_PARAMETER: "1"})

        assert response.status_code == 302
        assert response.headers["Location"] == ERROR_URL
        assert count(User) == 0
        assert count(Partial) == 1


@pytest.mark.usefixtures("_facebook_response")
class TestSessionResume:
    """A pipeline halted for a logged in user resumes on the next request.

    social-auth-core puts the user and the association of the resumed flow
    back on the loaded partial, which the storage must not try to store.
    """

    @pytest.fixture
    def session_app(self, app):
        app.config.update(
            SOCIAL_AUTH_PIPELINE=SESSION_PIPELINE,
            SOCIAL_AUTH_LOGIN_ERROR_URL=ERROR_URL,
        )
        return app

    @pytest.mark.usefixtures("session_app")
    def test_resume_associates_the_logged_in_user(self, client, login, user):
        login(user)

        halted = client.get("/complete/facebook?code=2&state=1")
        assert halted.headers["Location"] == HALT_URL
        assert count(Partial) == 1
        assert count(UserSocialAuth) == 0

        resumed = client.get("/complete/facebook?code=2&state=1")

        assert resumed.status_code == 302
        assert resumed.headers["Location"] == "/accounts/profile/"
        assert count(Partial) == 0
        assert [association.provider for association in user.social_auth] == ["facebook"]
