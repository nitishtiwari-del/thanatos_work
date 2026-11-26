"""Flask strategy for Social Auth"""

from __future__ import annotations

from typing import TYPE_CHECKING, Any
from urllib.parse import urljoin

from flask import Response, has_request_context, redirect, render_template, render_template_string
from flask import session as flask_session
from social_core.strategy import BaseStrategy, BaseTemplateStrategy
from social_core.utils import (
    PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME,
    module_member,
)
from sqlalchemy import inspect
from sqlalchemy.orm import InstanceState
from werkzeug.datastructures import MultiDict

from .db import session as db_session
from .settings import get_setting as get_app_setting

if TYPE_CHECKING:
    from flask import Request
    from social_core.backends.base import BaseAuth
    from social_core.storage import PartialMixin

PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER = "partial_pipeline_confirm_nonce"
RESUME_CONFIRMATION_TEMPLATE = "social_flask/partial_pipeline_external_resume.html"
CONFIRMATION_NONCE_LENGTH = 32


class FlaskTemplateStrategy(BaseTemplateStrategy):
    def render_template(self, tpl, context):
        return render_template(tpl, **(context or {}))

    def render_string(self, html, context):
        return render_template_string(html, **(context or {}))


class FlaskStrategy(BaseStrategy):
    DEFAULT_TEMPLATE_STRATEGY = FlaskTemplateStrategy

    def __init__(self, storage, request: Request | None = None, tpl=None) -> None:
        self.request = request
        self._session: dict[str, Any] | None = None
        super().__init__(storage, tpl)

    def _require_request(self) -> Request:
        if self.request is None:
            msg = "This strategy operation requires an HTTP request"
            raise RuntimeError(msg)
        return self.request

    @property
    def session(self):
        """Return the Flask session, or a plain dict when there is no request."""
        if self.request is not None and has_request_context():
            return flask_session
        if self._session is None:
            self._session = {}
        return self._session

    def get_setting(self, name):
        value = get_app_setting(name)
        # Force text on URL named settings so that a lazily evaluated value
        # is usable as a redirect target.
        if name.endswith("_URL") and value is not None and not isinstance(value, str):
            value = str(value)
        return value

    def request_data(self, merge=True) -> MultiDict:
        if not self.request:
            return MultiDict()
        if merge:
            # Form values come first so that they win over the query string
            # ones, which are kept available through getlist()
            data = MultiDict(self.request.form)
            data.update(self.request.args)
            return data
        if self.request.method == "POST":
            return self.request_post()
        return self.request_get()

    def request_host(self) -> str | None:
        if self.request:
            return self.request.host
        return None

    def request_is_secure(self) -> bool:
        """Is the request using HTTPS?"""
        return self._require_request().is_secure

    def request_path(self) -> str:
        """Path of the current request"""
        return self._require_request().path

    def request_port(self):
        """Port in use for this request"""
        return self._require_request().environ.get("SERVER_PORT")

    def request_get(self) -> MultiDict:
        """Request GET data"""
        return MultiDict(self._require_request().args)

    def request_post(self) -> MultiDict:
        """Request POST data"""
        return MultiDict(self._require_request().form)

    def redirect(self, url):
        return redirect(url)

    def html(self, content) -> Response:
        return Response(content, mimetype="text/html")

    def partial_pipeline_external_resume_confirmation(  # type: ignore[override]
        self,
        backend: BaseAuth,
        partial: PartialMixin,
        request_data: dict[str, Any],
    ) -> Response | None:
        if not self.request:
            return None

        nonce = self.random_string(CONFIRMATION_NONCE_LENGTH)
        self.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, nonce)
        confirmation_parameter = backend.setting(
            "PARTIAL_PIPELINE_EXTERNAL_RESUME_CONFIRMATION_PARAMETER",
            "partial_pipeline_confirm",
        )
        return self.html(
            render_template(
                RESUME_CONFIRMATION_TEMPLATE,
                action_url=self.request.path,
                backend=backend,
                backend_name=backend.name,
                confirmation_parameter=confirmation_parameter,
                confirmation_value="1",
                confirmation_nonce_parameter=PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER,
                confirmation_nonce=nonce,
            )
        )

    def partial_pipeline_external_resume_confirmed(
        self,
        backend: BaseAuth,
        request_data: dict[str, Any],
    ) -> bool:
        if not self.request or self.request.method != "POST":
            return False

        confirmation_parameter = backend.setting(
            "PARTIAL_PIPELINE_EXTERNAL_RESUME_CONFIRMATION_PARAMETER",
            "partial_pipeline_confirm",
        )
        if not confirmation_parameter or confirmation_parameter not in request_data:
            return False

        expected_nonce = self.session_get(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME)
        submitted_nonce = request_data.get(PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER)
        return bool(expected_nonce) and submitted_nonce == expected_nonce

    def authenticate(self, backend, *args, **kwargs):
        kwargs["strategy"] = self
        kwargs["storage"] = self.storage
        kwargs["backend"] = backend
        # Pipelines are run against the request bound to this strategy
        kwargs.pop("request", None)
        args, kwargs = self.clean_authenticate_args(self.request, *args, **kwargs)
        authenticated = backend.authenticate(*args, **kwargs)
        if authenticated is not None:
            authenticated.backend = f"{backend.__module__}.{backend.__class__.__name__}"
        return authenticated

    def clean_authenticate_args(self, request, *args, **kwargs):
        # pipelines don't want a positional request argument
        kwargs["request"] = request
        return args, kwargs

    def session_get(self, name, default=None):
        return self.session.get(name, default)

    def session_set(self, name, value) -> None:
        session = self.session
        session[name] = value
        if hasattr(session, "modified"):
            session.modified = True

    def session_pop(self, name):
        return self.session.pop(name, None)

    def session_setdefault(self, name, value):
        return self.session.setdefault(name, value)

    def build_absolute_uri(self, path=None):
        if self.request:
            if path is None:
                return self.request.url
            return urljoin(self.request.url_root, path)
        return path

    def to_session_value(self, val):
        """
        Convert values that are instance of a model to a dictionary with
        enough information to retrieve the instance back later.
        """
        if isinstance(val, MultiDict):
            return val.to_dict()
        state = inspect(val, raiseerr=False)
        if isinstance(state, InstanceState):
            mapper = state.mapper
            pk_property = mapper.get_property_by_column(mapper.primary_key[0])
            return {
                "pk": getattr(val, pk_property.key),
                "ctype": f"{type(val).__module__}.{type(val).__qualname__}",
            }
        return val

    def from_session_value(self, val):
        """Convert back the instance saved by self.to_session_value."""
        if isinstance(val, dict) and "pk" in val and "ctype" in val:
            model = module_member(val["ctype"])
            return db_session.get(model, val["pk"])
        return val

    def get_language(self) -> str:
        """Return current language"""
        return self.setting("LANGUAGE_CODE", "en-us")
