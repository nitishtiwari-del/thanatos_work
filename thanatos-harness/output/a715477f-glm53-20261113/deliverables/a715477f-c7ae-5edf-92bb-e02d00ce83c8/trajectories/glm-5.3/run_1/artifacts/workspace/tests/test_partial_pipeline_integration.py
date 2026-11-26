"""End-to-end tests for the external partial pipeline resume.

They run the whole flow through ``social_core.actions.do_complete``: a
pipeline stored with ``allow_external_resume`` asks for a confirmation form
when it is resumed from outside, and the confirmation nonce stored in the
session unlocks the resume.
"""

from __future__ import annotations

from unittest import mock

from sqlalchemy import select
from social_core.actions import do_complete
from social_core.pipeline.utils import partial_store
from social_core.utils import (
    PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME,
    PARTIAL_TOKEN_PENDING_REQUEST_SESSION_NAME,
    PARTIAL_TOKEN_PENDING_SESSION_NAME,
    PARTIAL_TOKEN_SESSION_NAME,
)

from social_flask.db import QuerySet
from social_flask.models import Partial, User, UserSocialAuth
from social_flask.strategy import PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER
from social_flask.utils import load_backend, load_strategy
from social_flask.views import _do_login


def test_external_resume_confirmation(app):
    with app.test_request_context("/complete/facebook/", method="POST", data={"verification_code": "code"}):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        partial = partial_store(strategy, backend, 1, response={"email": "x@example.com"})
        partial.data["allow_external_resume"] = True
        partial.save()
        strategy.session_set(PARTIAL_TOKEN_SESSION_NAME, partial.token)

    with app.test_request_context(
        f"/complete/facebook/?partial_token={partial.token}",
        method="POST",
        data={"partial_pipeline_confirm": "1"},
    ):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        result = do_complete(backend, _do_login, redirect_name="next")
        nonce = strategy.session_get(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME)
        pending_token = strategy.session_get(PARTIAL_TOKEN_PENDING_SESSION_NAME)
        pending_request = strategy.session_get(PARTIAL_TOKEN_PENDING_REQUEST_SESSION_NAME)

    assert result.status_code == 200
    content = result.get_data(as_text=True)
    assert 'action="/complete/facebook/"' in content
    assert 'name="partial_pipeline_confirm"' in content
    assert f'name="{PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER}"' in content
    assert 'value="1"' in content
    assert f'value="{nonce}"' in content
    # the partial token and the verification code never reach the page
    assert partial.token not in content
    assert "verification_code" not in content
    assert len(nonce) == 32
    assert pending_token == partial.token
    assert pending_request["partial_token"] == partial.token


def test_external_resume_confirmed_completes(app):
    with app.test_request_context("/complete/facebook/", method="POST", data={"verification_code": "code"}):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        partial = partial_store(strategy, backend, 1, response={"email": "x@example.com"})
        partial.data["allow_external_resume"] = True
        partial.save()
        strategy.session_set(PARTIAL_TOKEN_SESSION_NAME, partial.token)

    with app.test_request_context(
        f"/complete/facebook/?partial_token={partial.token}",
        method="POST",
        data={"partial_pipeline_confirm": "1"},
    ):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        do_complete(backend, _do_login, redirect_name="next")
        session_state = {
            PARTIAL_TOKEN_PENDING_SESSION_NAME: strategy.session_get(PARTIAL_TOKEN_PENDING_SESSION_NAME),
            PARTIAL_TOKEN_PENDING_REQUEST_SESSION_NAME: strategy.session_get(
                PARTIAL_TOKEN_PENDING_REQUEST_SESSION_NAME
            ),
            PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME: strategy.session_get(
                PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME
            ),
        }

    with app.test_request_context(
        f"/complete/facebook/?partial_token={partial.token}",
        method="POST",
        data={
            "partial_pipeline_confirm": "1",
            PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER: session_state[
                PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME
            ],
        },
    ):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        for name, value in session_state.items():
            strategy.session_set(name, value)

        with (
            mock.patch.object(backend, "user_data", return_value={"id": "fb-user-1"}),
            mock.patch.object(backend, "request", return_value=mock.Mock(json=lambda: {"access_token": "1"})),
        ):
            result = do_complete(backend, _do_login, redirect_name="next")

    assert result.status_code == 302
    assert result.headers["Location"] == "/accounts/profile/"
    assert len(QuerySet(select(UserSocialAuth))) == 1
    assert len(QuerySet(select(User))) == 1
    assert len(QuerySet(select(Partial))) == 0


def test_confirmation_through_blueprint(app, client):
    """The confirmation form is also served by the complete endpoint."""
    with app.test_request_context("/complete/facebook/", method="POST"):
        strategy = load_strategy()
        backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")
        partial = partial_store(strategy, backend, 1, response={})
        partial.data["allow_external_resume"] = True
        partial.save()

    with client.session_transaction() as flask_session:
        flask_session[PARTIAL_TOKEN_SESSION_NAME] = partial.token

    response = client.post(
        f"/complete/facebook?partial_token={partial.token}", data={"partial_pipeline_confirm": "1"}
    )
    assert response.status_code == 200
    content = response.get_data(as_text=True)
    assert 'action="/complete/facebook"' in content
    assert 'name="partial_pipeline_confirm"' in content
    assert f'name="{PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER}"' in content
