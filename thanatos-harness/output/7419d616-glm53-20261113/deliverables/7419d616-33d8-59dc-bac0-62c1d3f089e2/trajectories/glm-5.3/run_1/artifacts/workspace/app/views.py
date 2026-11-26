"""The view layer: the dispatch, the headers and the error envelopes.

Status codes, headers and error bodies are shared here rather than
hand-rolled per route. The pipeline resolves content negotiation, then the
caller, then the permission, and only then picks the handler, so a bad verb on
a protected path answers with the credential failure rather than 405.
"""

from __future__ import annotations

import re

from app import exceptions, negotiation, settings, wire
from app.parsers import (
    FormParser, JSONParser, MultiPartParser,
)
from app.request import Request

HTTP_METHOD_NAMES = (
    'get', 'post', 'put', 'patch', 'delete', 'head', 'options', 'trace',
)
DEFAULT_PARSERS = (JSONParser, FormParser, MultiPartParser)
cc_delim_re = re.compile(r',\s*')


def resolve_dotted_path(path):
    """Resolve a dotted path to the class or object it names."""
    if not isinstance(path, str):
        return path
    import importlib

    module_name, _, attribute = path.rpartition('.')
    module = importlib.import_module(module_name)
    return getattr(module, attribute)


def instantiate(entry):
    """A class instantiated, or the instance it already is."""
    if isinstance(entry, str):
        entry = resolve_dotted_path(entry)
    return entry() if isinstance(entry, type) else entry


class View:
    """A route handler with the retired stack's dispatch contract.

    A policy left unset falls through to the configured default, exactly as
    the retired stack resolved the policies a view did not name.
    """

    http_method_names = HTTP_METHOD_NAMES
    name = None
    suffix = None
    description = None

    renderer_classes = None
    parser_classes = None
    authentication_classes = None
    permission_classes = None
    metadata_class = None

    def __init__(self, **kwargs):
        self.headers = {}

    @classmethod
    def as_view(cls, **initkwargs):
        """Bind the handler a plain route resolves to, the way it was bound.

        The instance the request is served on is created per request, so no
        state is shared between them.
        """

        def view(request, **kwargs):
            instance = cls(**initkwargs)
            return instance.dispatch(request, **kwargs)

        view.cls = cls
        view.initkwargs = initkwargs
        return view

    # -- policies ----------------------------------------------------------

    @property
    def allowed_methods(self) -> list:
        """The verbs the bound handlers cover, in the framework's order."""
        return [
            method.upper() for method in self.http_method_names
            if hasattr(self, method)
        ]

    @property
    def default_response_headers(self) -> dict:
        headers = {'Allow': ', '.join(self.allowed_methods)}
        if len(self.get_renderers()) > 1:
            headers['Vary'] = 'Accept'
        return headers

    def get_authenticators(self) -> list:
        classes = self.authentication_classes
        if classes is None:
            classes = settings.API['DEFAULT_AUTHENTICATION_CLASSES']
        return [instantiate(entry) for entry in classes]

    def get_permissions(self) -> list:
        return [instantiate(entry) for entry in self.permission_classes or ()]

    def get_renderers(self) -> list:
        classes = self.renderer_classes
        if classes is None:
            classes = negotiation.renderers()
        return [instantiate(entry) for entry in classes]

    def get_parsers(self) -> list:
        return [instantiate(entry) for entry in self.parser_classes
                or DEFAULT_PARSERS]

    def get_format_suffix(self, **kwargs):
        return kwargs.get('format')

    def perform_content_negotiation(self, request, force: bool = False):
        """The renderer and media type the response is rendered with."""
        renderers = self.get_renderers()
        try:
            return negotiation.select_renderer(
                request, renderers, self.get_format_suffix(**request.kwargs)
            )
        except Exception:
            if force:
                return (renderers[0], renderers[0].media_type)
            raise

    def perform_authentication(self, request) -> None:
        """Resolve the caller before the permission is checked."""
        request.authenticate(self.get_authenticators())

    def check_permissions(self, request) -> None:
        """Reject the request when a permission refuses it."""
        for permission in self.get_permissions():
            if not permission.has_permission(request, self):
                self.permission_denied(
                    request, message=getattr(permission, 'message', None)
                )

    def check_object_permissions(self, request, obj) -> None:
        """Reject the request when a permission refuses the object."""
        for permission in self.get_permissions():
            if not permission.has_object_permission(request, self, obj):
                self.permission_denied(
                    request, message=getattr(permission, 'message', None)
                )

    def permission_denied(self, request, message=None) -> None:
        """The credential failure an unidentified caller answers with."""
        if request.authenticators and not request.successful_authenticator:
            raise exceptions.NotAuthenticated()
        raise exceptions.PermissionDenied(detail=message)

    def get_authenticate_header(self, request):
        """The header the first authenticator advertises."""
        authenticators = self.get_authenticators()
        if authenticators:
            return authenticators[0].authenticate_header(request)

    # -- the dispatch ------------------------------------------------------

    def setup(self, request, **kwargs) -> None:
        """Bind the handlers the request phase needs, as the base stack did."""
        if hasattr(self, 'get') and not hasattr(self, 'head'):
            self.head = self.get

    def initialize_request(self, request, **kwargs) -> 'Request':
        """The request the pipeline handles, its caller carried beside it."""
        return request

    def dispatch(self, request, **kwargs) -> wire.Response:
        """Run the pipeline and render the response it produced."""
        self.setup(request, **kwargs)
        request = self.initialize_request(request, **kwargs)
        request.kwargs = kwargs
        self.request = request
        self.kwargs = kwargs
        self.headers = self.default_response_headers

        try:
            self.initial(request)
            if request.method.lower() in self.http_method_names:
                handler = getattr(
                    self, request.method.lower(), self.http_method_not_allowed
                )
            else:
                handler = self.http_method_not_allowed
            response = handler(request, **kwargs)
        except Exception as exc:
            response = self.handle_exception(exc)

        return self.finalize_response(request, response)

    def initial(self, request) -> None:
        """Content negotiation, then the caller, then the permission."""
        request.accepted_renderer, request.accepted_media_type = (
            self.perform_content_negotiation(request)
        )
        self.perform_authentication(request)
        self.check_permissions(request)

    def finalize_response(self, request, response) -> wire.Response:
        """Stamp the shared headers on the response the route produced.

        The renderer the request negotiated re-renders the document when it
        is not the JSON one, so the page the ``api`` format serves is built
        from the same document the JSON body was.
        """
        if not getattr(request, 'accepted_renderer', None):
            (request.accepted_renderer,
             request.accepted_media_type) = self.perform_content_negotiation(
                request, force=True
            )

        vary = self.headers.pop('Vary', None)
        if vary is not None:
            wire.patch_vary(response, cc_delim_re.split(vary))

        for key, value in self.headers.items():
            response.headers[key] = value

        if response.data is not None and request.accepted_renderer is not None:
            request.accepted_renderer.render_data(
                response, self.get_renderer_context())

        return response

    def get_renderer_context(self) -> dict:
        """The context the renderer builds its page from."""
        return {
            'view': self,
            'args': getattr(self, 'args', ()),
            'kwargs': getattr(self, 'kwargs', {}),
            'request': self.request,
        }

    def handle_exception(self, exc) -> wire.Response:
        """Render the exception the route raised as a response."""
        if isinstance(exc, (
                exceptions.NotAuthenticated,
                exceptions.AuthenticationFailed,
        )):
            auth_header = self.get_authenticate_header(self.request)
            if auth_header:
                exc.auth_header = auth_header
            else:
                exc.status_code = wire.HTTP_403_FORBIDDEN

        response = self.exception_handler(exc)
        if response is None:
            raise exc
        response.exception = True
        return response

    def exception_handler(self, exc) -> wire.Response:
        """The envelope an exception the route raised is rendered into."""
        if isinstance(exc, exceptions.Http404):
            exc = exceptions.NotFound(*(exc.args))

        if isinstance(exc, exceptions.APIException):
            headers = {}
            if getattr(exc, 'auth_header', None):
                headers['WWW-Authenticate'] = exc.auth_header
            if isinstance(exc.detail, (list, dict)):
                data = exc.detail
            else:
                data = {'detail': exc.detail}
            return wire.json_response(data, status=exc.status_code,
                                      headers=headers)

        return None

    def http_method_not_allowed(self, request, **kwargs):
        """The 405 the unsupported verb answers with."""
        raise exceptions.MethodNotAllowed(request.method)

    # -- the OPTIONS document ---------------------------------------------

    def options(self, request, **kwargs) -> wire.Response:
        """The metadata document ``OPTIONS`` answers with."""
        return wire.json_response(self.metadata(request))

    def metadata(self, request) -> dict:
        """The actions and formats the route offers."""
        document = {
            'name': self.get_view_name(),
            'description': self.get_view_description(),
            'renders': [
                renderer.media_type for renderer in self.get_renderers()
            ],
            'parses': [parser.media_type for parser in self.get_parsers()],
        }
        if hasattr(self, 'get_serializer'):
            actions = self.determine_actions(request)
            if actions:
                document['actions'] = actions
        return document

    def determine_actions(self, request) -> dict:
        """The writable fields the route's writers may supply."""
        from app import metadata

        actions = {}
        for method in ({'PUT', 'POST'} & set(self.allowed_methods)):
            self.request = self.clone_request(request, method)
            try:
                self.check_permissions(self.request)
                if method == 'PUT' and hasattr(self, 'get_object'):
                    self.get_object()
            except (exceptions.APIException, exceptions.Http404):
                pass
            else:
                serializer = self.get_serializer()
                actions[method] = metadata.field_information(serializer)
            finally:
                self.request = request
        return actions

    def clone_request(self, request, method: str):
        """A copy of the request that names another verb."""
        clone = Request.__new__(Request)
        clone.__dict__.update(request.__dict__)
        clone.method = method
        clone.kwargs = request.kwargs
        clone.authentication_classes = (
            request.__dict__.get('authentication_classes')
        )
        clone.user = request.user
        clone.auth = request.auth
        clone.successful_authenticator = request.successful_authenticator
        clone.authenticators = request.authenticators
        return clone

    def get_view_name(self) -> str:
        """The name the route is reported under."""
        from app import formatting

        name = self.name
        if name is None:
            name = type(self).__name__
            name = formatting.remove_trailing_string(name, 'View')
            name = formatting.remove_trailing_string(name, 'ViewSet')
            name = formatting.camelcase_to_spaces(name)
            if self.suffix:
                name += ' ' + self.suffix
        return name

    def get_view_description(self) -> str:
        """The description the route is reported under."""
        description = self.description
        if description is None:
            description = type(self).__doc__ or ''
        return formatting_dedent(description)

    def get_serializer_context(self) -> dict:
        return {
            'request': self.request,
            'session': self.request.session,
            'view': self,
        }


def formatting_dedent(text: str) -> str:
    from app import formatting

    return formatting.dedent(text)
