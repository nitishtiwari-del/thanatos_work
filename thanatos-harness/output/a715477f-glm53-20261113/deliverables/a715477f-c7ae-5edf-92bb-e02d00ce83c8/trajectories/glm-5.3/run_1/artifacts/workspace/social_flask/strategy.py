"""Flask strategy for Social Auth"""

from __future__ import annotations

from typing import TYPE_CHECKING, Any
from urllib.parse import urljoin

from flask import (
    Response,
    current_app,
    has_request_context,
    make_response,
    redirect,
    render_template,
    render_template_string,
    session as flask_session,
)
from jinja2 import TemplateNotFound
from social_core.strategy import BaseStrategy, BaseTemplateStrategy
from social_core.utils import (
    PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME,
    module_member,
)
from sqlalchemy.orm import DeclarativeBase
from werkzeug.datastructures import MultiDict

from .db import primary_key_value, session as db_session
from .settings import get_setting, get_setting_default

if TYPE_CHECKING:
    from social_core.backends.base import BaseAuth
    from social_core.storage import PartialMixin

PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER = "partial_pipeline_confirm_nonce"
RESUME_CONFIRMATION_TEMPLATE = "social_flask/partial_pipeline_external_resume.html"


class FlaskTemplateStrategy(BaseTemplateStrategy):
    def render_template(self, tpl: str, context: dict[str, Any] | None) -> str:
        return render_template(tpl, **(context or {}))

    def render_string(self, html: str, context: dict[str, Any] | None) -> str:
        return render_template_string(html, **(context or {}))


class FlaskStrategy(BaseStrategy):
    DEFAULT_TEMPLATE_STRATEGY = FlaskTemplateStrategy

    def __init__(self, storage, request=None, tpl=None) -> None:
        self.request = request
        self._session = None
        # Flask keeps the session on the request context instead of on the
        # request object.
        if request is not None and has_request_context():
            self.session = flask_session
        super().__init__(storage, tpl)

    def _require_request(self):
        if self.request is None:
            msg = "This strategy operation requires an HTTP request"
            raise RuntimeError(msg)
        return self.request

    @property
    def session(self) -> dict:
        if self._session is None:
            self._session = {}
        return self._session

    @session.setter
    def session(self, value: dict) -> None:
        self._session = value

    def get_setting(self, name):
        value = get_setting(name)
        # Force text on URL named settings, so that a lazily evaluated value
        # configured on the application is usable.
        if name.endswith("_URL") and not isinstance(value, str):
            value = str(value() if callable(value) else value)
        return value

    def request_data(self, merge: bool = True):
        if not self.request:
            return {}
        if merge:
            data = MultiDict(self.request.args)
            data.update(self.request.form)
        elif self.request.method == "POST":
            data = MultiDict(self.request.form)
        else:
            data = MultiDict(self.request.args)
        return data

    def request_host(self):
        if self.request:
            return self.request.host
        return None

    def request_is_secure(self) -> bool:
        """Is the request using HTTPS?"""
        return bool(self._require_request().is_secure)

    def request_path(self) -> str:
        """Path of the current request"""
        return self._require_request().path

    def request_port(self):
        """Port in use for this request"""
        return self._require_request().environ.get("SERVER_PORT")

    def request_get(self):
        """Request GET data"""
        return MultiDict(self._require_request().args)

    def request_post(self):
        """Request POST data"""
        return MultiDict(self._require_request().form)

    def redirect(self, url: str) -> Response:
        return redirect(url)

    def html(self, content: str) -> Response:
        return current_app.response_class(content, content_type="text/html; charset=utf-8")

    def partial_pipeline_external_resume_confirmation(  # type: ignore[override]
        self,
        backend: BaseAuth,
        partial: PartialMixin,
        request_data: dict[str, Any],
    ) -> Response | None:
        if not self.request:
            return None

        nonce = self.random_string(32)
        self.session_set(PARTIAL_TOKEN_PENDING_CONFIRMATION_SESSION_NAME, nonce)
        confirmation_parameter = backend.setting(
            "PARTIAL_PIPELINE_EXTERNAL_RESUME_CONFIRMATION_PARAMETER",
            "partial_pipeline_confirm",
        )
        return make_response(
            render_template(
                RESUME_CONFIRMATION_TEMPLATE,
                action_url=self.request.path,
                backend=backend,
                backend_name=backend.name,
                confirmation_parameter=confirmation_parameter,
                confirmation_value="1",
                confirmation_nonce_parameter=(PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER),
                confirmation_nonce=nonce,
                partial=partial,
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

    def render_html(self, tpl=None, html=None, context=None) -> str:
        if not tpl and not html:
            msg = "Missing template or html parameters"
            raise ValueError(msg)
        context = context or {}
        try:
            return self.tpl.render_template(tpl, context)
        except (TemplateNotFound, TypeError):
            return self.tpl.render_string(html, context)

    def authenticate(self, backend: BaseAuth, *args, **kwargs):
        kwargs["strategy"] = self
        kwargs["storage"] = self.storage
        kwargs["backend"] = backend
        args, kwargs = self.clean_authenticate_args(*args, **kwargs)
        user = backend.authenticate(*args, **kwargs)
        if user is not None:
            user.backend = f"{backend.__module__}.{backend.__class__.__name__}"
        return user

    def clean_authenticate_args(self, request=None, *args, **kwargs):
        # pipelines don't want a positional request argument, and a request
        # given by the caller has to reach the backend unchanged
        kwargs.setdefault("request", request if request is not None else self.request)
        return args, kwargs

    def session_get(self, name, default=None):
        return self.session.get(name, default)

    def session_set(self, name, value) -> None:
        self.session[name] = value
        if hasattr(self.session, "modified"):
            self.session.modified = True

    def session_pop(self, name):
        return self.session.pop(name, None)

    def session_setdefault(self, name, value):
        return self.session.setdefault(name, value)

    def build_absolute_uri(self, path=None):
        if not self.request:
            return path
        root = self.request.url_root
        if not path or path == "/":
            return root
        return urljoin(root, path)

    def to_session_value(self, val):
        """
        Convert values that are model instances into a dictionary with enough
        information to retrieve the instance back later.
        """
        if isinstance(val, MultiDict):
            val = val.to_dict()
        elif isinstance(val, DeclarativeBase):
            val = {
                "pk": primary_key_value(val),
                "ctype": f"{type(val).__module__}.{type(val).__qualname__}",
            }
        return val

    def from_session_value(self, val):
        """Convert back the instance saved by ``to_session_value``."""
        if isinstance(val, dict) and "pk" in val and "ctype" in val:
            model = module_member(val["ctype"])
            val = db_session.get(model, val["pk"])
        return val

    def get_language(self) -> str:
        """Return current language"""
        return get_setting_default("LANGUAGE_CODE", "en-us")


__all__ = [
    "FlaskStrategy",
    "FlaskTemplateStrategy",
    "PARTIAL_PIPELINE_CONFIRMATION_NONCE_PARAMETER",
    "RESUME_CONFIRMATION_TEMPLATE",
]
