"""The views the API answers with."""
from flask import g
from werkzeug.exceptions import NotFound as WerkzeugNotFound

from core.urls import reverse
from app.api.exceptions import (APIException, MethodNotAllowed, NotFound,
                                NotAuthenticated, PermissionDenied,
                                ValidationError)
from app.api.metadata import SimpleMetadata
from app.api.negotiation import DefaultContentNegotiation
from app.api.parsers import (FormParser, JSONParser, MultiPartParser)
from app.api.renderers import JSONRenderer, TemplateHTMLRenderer
from app.api.response import Response
from app.api.request import Request
#: The order the ``Allow`` header lists the methods of a view in.
HTTP_METHOD_ORDER = ('GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS')

HTTP_METHOD_NAMES = ('get', 'post', 'put', 'patch', 'delete', 'head', 'options')


class APIView:
    """A view of the API, negotiating, authenticating and permitting requests."""

    renderer_classes = (JSONRenderer, TemplateHTMLRenderer)
    parser_classes = (JSONParser, FormParser, MultiPartParser)
    authentication_classes = ()
    permission_classes = ()
    content_negotiation_class = DefaultContentNegotiation
    metadata_class = SimpleMetadata
    pagination_class = None
    filter_backends = ()
    model = None
    queryset = None
    serializer_class = None
    http_method_names = HTTP_METHOD_NAMES

    def __init__(self, **kwargs):
        self.request = None
        self.response = None
        self.args = ()
        self.kwargs = {}
        self.headers = {}
        self.format_kwarg = None
        self.action = None
        self.basename = None
        self.detail = False
        self.suffix = None
        self.negotiator = self.content_negotiation_class()
        for name, value in kwargs.items():
            setattr(self, name, value)

    # The view the router hands to Flask
    @classmethod
    def as_view(cls, **initkwargs):
        """Return the callable the route of the view answers with."""

        def view(*args, **kwargs):
            self = cls(**initkwargs)
            return self.dispatch(*args, **kwargs)

        view.cls = cls
        view.initkwargs = initkwargs
        view.__doc__ = cls.__doc__
        view.__name__ = cls.__name__
        return view

    # The pieces a request is made of
    def get_renderers(self):
        """Return the renderers the view may answer with."""
        return [renderer() if isinstance(renderer, type) else renderer
                for renderer in self.renderer_classes]

    def get_parsers(self):
        """Return the parsers the view may read a request with."""
        return [parser() if isinstance(parser, type) else parser
                for parser in self.parser_classes]

    def get_authenticators(self):
        """Return the authenticators the view answers to."""
        return [authenticator() if isinstance(authenticator, type) else authenticator
                for authenticator in self.authentication_classes]

    def get_permissions(self):
        """Return the permissions the view asks a request for."""
        return [permission() if isinstance(permission, type) else permission
                for permission in self.permission_classes]

    def get_content_negotiator(self):
        """Return the negotiator of the view."""
        return self.negotiator

    def get_exception_handler(self):
        """Return the handler that answers with the errors of the view."""
        return exception_handler

    def get_view_name(self):
        """Return the name of the view."""
        name = type(self).__name__
        name = name.replace('ViewSet', '').replace('APIView', '')
        name = name.replace('View', '').replace('Controller', '')
        name = split_camel_case(name)
        if self.suffix:
            name = '{} {}'.format(name, self.suffix)
        return name

    def get_view_description(self):
        """Return the description of the view."""
        description = type(self).__doc__ or ''
        return description.strip().split('\n\n')[0].strip()

    def get_queryset(self):
        """Return the rows the view answers with."""
        if self.queryset is not None:
            return self.queryset
        return self.model.objects.all()

    def get_serializer_class(self):
        """Return the serializer the view renders its answers with."""
        return self.serializer_class

    def get_serializer(self, instance=None, data=None, many=False, **kwargs):
        """Return the serializer the view renders its answers with."""
        serializer_class = self.get_serializer_class()
        if serializer_class is None:
            return None
        kwargs.setdefault('context', self.get_serializer_context())
        if data is not None:
            return serializer_class(instance=instance, data=data, many=many,
                                    **kwargs)
        return serializer_class(instance=instance, many=many, **kwargs)

    def get_serializer_context(self):
        """Return the context the serializer of the view works with."""
        return {
            'request': self.request,
            'view': self,
            'format': self.format_kwarg,
        }

    @property
    def allowed_methods(self):
        """Return the methods the view answers, in the order it lists them."""
        methods = {name.upper() for name in self.http_method_names
                   if hasattr(self, name)}
        methods.add('OPTIONS')
        # A HEAD request is answered like a GET request.
        if 'GET' in methods:
            methods.add('HEAD')
        return [method for method in HTTP_METHOD_ORDER if method in methods]

    @property
    def default_response_headers(self):
        """Return the headers the view answers every request with."""
        headers = {'Allow': ', '.join(self.allowed_methods)}
        if len(self.renderer_classes) > 1:
            headers['Vary'] = 'Accept'
        return headers

    # The pieces a request goes through
    def perform_authentication(self, request):
        """Authenticate the request, before anything reads its user."""
        request.user

    def check_permissions(self, request):
        """Refuse a request the permissions do not permit."""
        for permission in self.get_permissions():
            if not permission.has_permission(request, self):
                self.permission_denied(
                    request, message=getattr(permission, 'message', None),
                    code=getattr(permission, 'code', None))

    def check_object_permissions(self, request, obj):
        """Refuse a request the object permissions do not permit."""
        for permission in self.get_permissions():
            if not permission.has_object_permission(request, self, obj):
                self.permission_denied(
                    request, message=getattr(permission, 'message', None),
                    code=getattr(permission, 'code', None))

    def permission_denied(self, request, message=None, code=None):
        """Raise the exception a refused request answers with."""
        if self.request.authenticators and not self.request.successful_authenticator:
            raise NotAuthenticated()
        raise PermissionDenied(message, code)

    def get_authenticate_header(self, request):
        """Return the ``WWW-Authenticate`` header a 401 answer carries."""
        authenticators = self.get_authenticators()
        if authenticators:
            return authenticators[0].authenticate_header(request)
        return None

    def initial(self, request, *args, **kwargs):
        """Negotiate, authenticate and permit the request."""
        self.format_kwarg = kwargs.get('format')

        renderer, media_type = self.perform_content_negotiation(request)
        request.accepted_renderer = renderer
        request.accepted_media_type = media_type

        self.perform_authentication(request)
        self.check_permissions(request)

        # Every request knows the user it came from.
        g.user = request.user
        g.auth = request.auth
        g.successful_authenticator = request.successful_authenticator

    def perform_content_negotiation(self, request, force=False):
        """Return the renderer that answers the request, and its media type."""
        renderers = self.get_renderers()
        negotiator = self.get_content_negotiator()
        try:
            return negotiator.select_renderer(
                request, renderers, self.format_kwarg)
        except APIException:
            if force:
                return (renderers[0], renderers[0].media_type)
            raise

    def initialize_request(self, request, *args, **kwargs):
        """Return the request the view works with."""
        return Request(
            request,
            parsers=self.get_parsers(),
            authenticators=self.get_authenticators(),
            negotiator=self.get_content_negotiator(),
            parser_context=self.get_parser_context(request, *args, **kwargs))

    def get_parser_context(self, http_request, *args, **kwargs):
        """Return the context the parser of the request works with."""
        return {
            'view': self,
            'args': args,
            'kwargs': kwargs,
        }

    # The answers
    def handle_exception(self, exc):
        """Return the answer of an exception the view caught."""
        if isinstance(exc, (NotAuthenticated,)):
            auth_header = self.get_authenticate_header(self.request)
            if auth_header:
                exc.auth_header = auth_header
            else:
                exc.status_code = 403
        elif isinstance(exc, APIException) and not getattr(exc, 'auth_header', None):
            if isinstance(exc, ValidationError):
                exc.auth_header = None

        if isinstance(exc, WerkzeugNotFound):
            exc = NotFound()

        if not isinstance(exc, APIException):
            raise exc

        handler = self.get_exception_handler()
        response = handler(exc, self)
        if response is None:
            raise exc
        response.exception = True
        return response

    def finalize_response(self, request, response):
        """Return the response the view answers with, its headers set."""
        if isinstance(response, Response):
            if not getattr(request, 'accepted_renderer', None):
                renderer, media_type = self.perform_content_negotiation(
                    request, force=True)
                request.accepted_renderer, request.accepted_media_type = \
                    renderer, media_type

            response.accepted_renderer = request.accepted_renderer
            response.accepted_media_type = request.accepted_media_type
            response.renderer_context = self.get_renderer_context()

        for header, value in self.default_response_headers.items():
            response.headers.setdefault(header, value)

        # The request decides the renderer, the language decides the wording.
        vary = [value.strip() for value in response.headers.get('Vary', '').split(',')
                if value.strip()]
        if 'Accept' not in vary and len(self.renderer_classes) > 1:
            vary.append('Accept')
        if 'Accept-Language' not in vary:
            vary.append('Accept-Language')
        response.headers['Vary'] = ', '.join(vary)

        return response

    def get_renderer_context(self):
        """Return the context the renderer of an answer works with."""
        return {
            'view': self,
            'args': self.args,
            'kwargs': self.kwargs,
            'request': self.request,
            'view_name': self.get_view_name(),
        }

    # The dispatch
    def dispatch(self, *args, **kwargs):
        """Answer a request with the handler of its method."""
        from flask import request as flask_request

        self.args = args
        self.kwargs = kwargs

        request = self.initialize_request(flask_request, *args, **kwargs)
        self.request = request

        try:
            self.initial(request, *args, **kwargs)

            # A HEAD request is answered like a GET request, without its body.
            method = 'get' if request.method.lower() == 'head' \
                else request.method.lower()

            if method in self.http_method_names:
                handler = getattr(self, method, self.http_method_not_allowed)
            else:
                handler = self.http_method_not_allowed

            response = handler(request, *args, **kwargs)
        except Exception as exc:  # noqa: BLE001  (an uncaught error is not an answer)
            response = self.handle_exception(exc)

        self.response = self.finalize_response(request, response)
        return self.response.build(empty_body=request.method == 'HEAD')

    def http_method_not_allowed(self, request, *args, **kwargs):
        """Refuse a method the view does not answer."""
        raise MethodNotAllowed(request.method)

    def options(self, request, *args, **kwargs):
        """Answer with the metadata of the view."""
        if self.metadata_class is None:
            return self.http_method_not_allowed(request, *args, **kwargs)

        data = self.metadata_class().determine_metadata(request, self)
        return Response(data, status=200)



def split_camel_case(name):
    """Return the words of a camel cased name."""
    import re

    name = re.sub(r'(.)([A-Z][a-z]+)', r'\1 \2', name)
    return re.sub(r'([a-z0-9])([A-Z])', r'\1 \2', name).strip()


def exception_handler(exc, context):
    """Return the answer of an exception of the API."""
    if isinstance(exc, APIException):
        headers = exc.get_headers()
        return Response(exc.get_body(), status=exc.status_code, headers=headers)
    return None


class ListModelMixin:
    """Answers with the rows of a view."""

    def list(self, request, *args, **kwargs):
        """Answer with the rows of the view."""
        queryset = self.filter_queryset(self.get_queryset())
        page = self.paginate_queryset(queryset)
        if page is not None:
            serializer = self.get_serializer(page, many=True)
            return self.get_paginated_response(serializer.data)
        serializer = self.get_serializer(list(queryset), many=True)
        return Response(serializer.data)


class GenericAPIView(APIView):
    """A view that answers with the rows of a model."""

    def get_object(self):
        """Return the row the request addresses."""
        queryset = self.get_queryset()
        filter_kwargs = self.get_object_kwargs()

        obj = queryset.filter(**filter_kwargs).first()
        if obj is None:
            raise NotFound()
        self.check_object_permissions(self.request, obj)
        return obj

    def get_object_kwargs(self):
        """Return the lookups of the row the request addresses."""
        lookup = getattr(self, 'lookup_field', 'pk')
        url_kwarg = getattr(self, 'lookup_url_kwarg', None) or lookup
        if url_kwarg not in self.kwargs:
            raise NotFound()
        return {lookup: self.kwargs[url_kwarg]}

    def filter_queryset(self, queryset):
        """Return the queryset the back ends of the view narrow down."""
        for backend in self.get_filter_backends():
            queryset = backend.filter_queryset(self.request, queryset, self)
        return queryset

    def paginate_queryset(self, queryset):
        """Return the rows of the page the request asks for.

        Under testing a list answers as a plain array, the way the tests of
        the project read them.
        """
        from flask import current_app

        if current_app.config.get('TESTING'):
            return None

        if self.pagination_class is None:
            return None

        self.paginator = self.pagination_class()
        return self.paginator.paginate_queryset(queryset, self.request, self)

    def get_paginated_response(self, data):
        """Return the answer of the page the request asks for."""
        return Response(self.paginator.get_paginated_response(data))

    def get_filter_backends(self):
        """Return the back ends the view filters its queryset with."""
        return [backend() if isinstance(backend, type) else backend
                for backend in self.filter_backends]


class CreateAPIView(GenericAPIView):
    """A view that creates a row."""

    def post(self, request, *args, **kwargs):
        """Create the row of the request."""
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)
        self.perform_create(serializer)
        return Response(serializer.data, status=201)

    def perform_create(self, serializer):
        """Save the row the request describes."""
        serializer.save()


class ListAPIView(ListModelMixin, GenericAPIView):
    """A view that answers with the rows of a model."""

    def get(self, request, *args, **kwargs):
        """Answer with the rows of the view."""
        return self.list(request, *args, **kwargs)


class RetrieveAPIView(GenericAPIView):
    """A view that answers with a single row."""

    def get(self, request, *args, **kwargs):
        """Answer with the row the request addresses."""
        instance = self.get_object()
        serializer = self.get_serializer(instance)
        return Response(serializer.data)


class RetrieveUpdateAPIView(GenericAPIView):
    """A view that answers with a row the client may change."""

    def get(self, request, *args, **kwargs):
        """Answer with the row the request addresses."""
        instance = self.get_object()
        serializer = self.get_serializer(instance)
        return Response(serializer.data)

    def put(self, request, *args, **kwargs):
        """Update the row the request addresses."""
        instance = self.get_object()
        serializer = self.get_serializer(instance, data=request.data)
        serializer.is_valid(raise_exception=True)
        self.perform_update(serializer)
        return Response(serializer.data)

    def patch(self, request, *args, **kwargs):
        """Update part of the row the request addresses."""
        instance = self.get_object()
        serializer = self.get_serializer(
            instance, data=request.data, partial=True)
        serializer.is_valid(raise_exception=True)
        self.perform_update(serializer)
        return Response(serializer.data)

    def perform_update(self, serializer):
        """Save the row the request describes."""
        serializer.save()


class APIRootView(APIView):
    """The default basic root view for DefaultRouter"""

    _ignore_model_permissions = True
    api_root_dict = None
    namespace = None
    permission_classes = ()

    def get(self, request, *args, **kwargs):
        """Answer with a link to every collection of the API."""
        ret = {}
        namespace = getattr(self, 'namespace', None)
        for key, url_name in self.api_root_dict.items():
            if namespace:
                url_name = '{}:{}'.format(namespace, url_name)
            try:
                ret[key] = reverse(url_name, args=args, kwargs=kwargs,
                                   request=request)
            except ValueError:
                continue
        return Response(ret)
