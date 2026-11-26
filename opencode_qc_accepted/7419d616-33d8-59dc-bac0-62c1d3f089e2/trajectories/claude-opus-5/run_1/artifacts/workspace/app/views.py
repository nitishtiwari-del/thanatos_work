"""The view layer: dispatching a request and publishing its answer."""

from typing import Any, Iterable, Mapping, Sequence
from urllib.parse import urljoin

from sqlalchemy import Select, inspect, select
from starlette.concurrency import run_in_threadpool

from app import settings, wire
from app.db import new_session
from app.metadata import SimpleMetadata
from app.negotiation import DefaultContentNegotiation
from app.parsers import FormParser, JSONParser, MultiPartParser
from app.permissions import AllowAny
from app.renderers import BrowsableAPIRenderer, JSONRenderer
from app.request import Request, build_request
from app.utils import import_string
from app.wire import (APIException, AuthenticationFailed, MethodNotAllowed,
                      NotAuthenticated, NotFound, PermissionDenied, Response)
from core.pagination import paginate


DEFAULT_AUTHENTICATION_CLASSES = [
    import_string(path)
    for path in settings.API['DEFAULT_AUTHENTICATION_CLASSES']
]


class APIView:
    """Answers one route."""

    renderer_classes: Sequence[Any] = [JSONRenderer, BrowsableAPIRenderer]
    parser_classes: Sequence[Any] = [JSONParser, FormParser, MultiPartParser]
    authentication_classes: Sequence[Any] = DEFAULT_AUTHENTICATION_CLASSES
    permission_classes: Sequence[Any] = [AllowAny]
    content_negotiation_class = DefaultContentNegotiation
    metadata_class = SimpleMetadata
    http_method_names = ['get', 'post', 'put', 'patch', 'delete', 'head',
                         'options', 'trace']

    @classmethod
    def as_asgi(cls, **initkwargs: Any) -> Any:
        """Return the ASGI application that answers this route."""
        async def view(scope: Mapping[str, Any], receive: Any,
                       send: Any) -> None:
            instance = cls.new(**initkwargs)
            request = await build_request(scope, receive,
                                          instance.get_parsers())
            response = await run_in_threadpool(instance.handle, request)
            await response(scope, receive, send)

        view.view_class = cls
        view.initkwargs = initkwargs
        return view

    @classmethod
    def new(cls, **initkwargs: Any) -> 'APIView':
        """Build the view that answers a single request."""
        instance = cls()
        for key, value in initkwargs.items():
            setattr(instance, key, value)
        instance.setup()
        return instance

    def setup(self) -> None:
        """Settle which methods this view answers."""
        if hasattr(self, 'get') and not hasattr(self, 'head'):
            self.head = self.get

    @property
    def allowed_methods(self) -> list[str]:
        """The methods this view answers, in the order they are declared."""
        return [method.upper() for method in self.http_method_names
                if hasattr(self, method)]

    def get_parsers(self) -> list[Any]:
        return [parser() for parser in self.parser_classes]

    def get_renderers(self) -> list[Any]:
        return [renderer() for renderer in self.renderer_classes]

    def get_authenticators(self) -> list[Any]:
        return [authenticator() for authenticator
                in self.authentication_classes]

    def get_permissions(self) -> list[Any]:
        return [permission() for permission in self.permission_classes]

    def handle(self, request: Request) -> Any:
        """Answer a request, holding one database session while it runs."""
        request.db = new_session()
        try:
            response = self.dispatch(request)
            return self.render_response(request, response)
        finally:
            request.db.close()

    def initialize(self, request: Request) -> None:
        """Hook for what a view settles before the handler runs."""

    def dispatch(self, request: Request) -> Response:
        """Run the handler of a request, or answer with its refusal."""
        self.request = request
        self.kwargs = {name: value
                       for name, value in request.path_params.items()
                       if name != 'format'}
        self.format_kwarg = request.path_params.get('format')
        self.initialize(request)
        try:
            self.initial(request)
            method = request.method.lower()
            handler = getattr(self, method, None) \
                if method in self.http_method_names else None
            if handler is None:
                raise MethodNotAllowed(request.method)
            return handler(request, **self.kwargs)
        except APIException as exc:
            return self.handle_exception(exc)

    def initial(self, request: Request) -> None:
        """Settle the renderer, the caller and their permissions."""
        renderer, media_type = self.perform_content_negotiation(request)
        self.accepted_renderer = renderer
        self.accepted_media_type = media_type
        request.accepted_renderer = renderer
        self.perform_authentication(request)
        self.check_permissions(request)

    def perform_content_negotiation(self, request: Request,
                                    force: bool = False) -> tuple[Any, str]:
        renderers = self.get_renderers()
        negotiator = self.content_negotiation_class()
        format_suffix = self.format_kwarg or request.query_params.get('format')
        if force:
            return renderers[0], renderers[0].media_type
        return negotiator.select_renderer(request, renderers, format_suffix)

    def perform_authentication(self, request: Request) -> None:
        request.authenticators = self.get_authenticators()
        for authenticator in request.authenticators:
            identified = authenticator.authenticate(request)
            if identified is not None:
                request.user, request.auth = identified
                request.successful_authenticator = authenticator
                return

    def check_permissions(self, request: Request) -> None:
        for permission in self.get_permissions():
            if not permission.has_permission(request, self):
                self.permission_denied(
                    request, message=getattr(permission, 'message', None))

    def check_object_permissions(self, request: Request, obj: Any) -> None:
        for permission in self.get_permissions():
            if not permission.has_object_permission(request, self, obj):
                self.permission_denied(
                    request, message=getattr(permission, 'message', None))

    def permission_denied(self, request: Request,
                          message: str | None = None) -> None:
        """Refuse a request, asking for credentials when there are none."""
        if getattr(request, 'authenticators', None) \
                and not request.successful_authenticator:
            raise NotAuthenticated()
        raise PermissionDenied(message)

    def get_authenticate_header(self, request: Request) -> str | None:
        """The scheme a refusal advertises, taken from the first scheme."""
        authenticators = self.get_authenticators()
        if authenticators:
            return authenticators[0].authenticate_header(request)
        return None

    def handle_exception(self, exc: APIException) -> Response:
        """Turn a refusal into the response it is published as."""
        if isinstance(exc, (NotAuthenticated, AuthenticationFailed)):
            auth_header = self.get_authenticate_header(self.request)
            if auth_header:
                exc.headers['WWW-Authenticate'] = auth_header
            else:
                exc.status_code = wire.HTTP_403_FORBIDDEN
        return Response(wire.exception_payload(exc), status=exc.status_code,
                        headers=exc.headers)

    def render_response(self, request: Request, response: Response) -> Any:
        """Render an answer into the response that goes on the wire."""
        renderer = getattr(self, 'accepted_renderer', None)
        if renderer is None:
            renderer, _ = self.perform_content_negotiation(request,
                                                           force=True)
        vary = ('Accept',) if len(self.renderer_classes) > 1 else ()
        return wire.build_response(
            request.method, response, renderer,
            allow=self.allowed_methods, vary=vary,
            context={'request': request, 'view': self, 'response': response},
        )

    def options(self, request: Request, *args: Any,
                **kwargs: Any) -> Response:
        """Describe this route."""
        metadata = self.metadata_class().determine_metadata(request, self)
        return Response(metadata)


class GenericAPIView(APIView):
    """A view that reads the rows of one model."""

    model: Any = None
    serializer_class: Any = None
    lookup_field = 'pk'
    filter_backends: Sequence[Any] = ()

    def get_queryset(self) -> Any:
        """The rows this view publishes."""
        return select(self.model)

    def filter_queryset(self, queryset: Any) -> Any:
        for backend in self.filter_backends:
            queryset = backend().filter_queryset(self.request, queryset, self)
        return queryset

    def get_items(self, queryset: Any) -> list[Any]:
        """Read the rows of a query."""
        if isinstance(queryset, Select):
            return list(self.request.db.scalars(queryset))
        return list(queryset)

    def get_object(self) -> Any:
        """The single row a detail route is about."""
        queryset = self.filter_queryset(self.get_queryset())
        primary_key, = inspect(self.model).primary_key
        lookup = self.kwargs[self.lookup_field]
        instance = self.request.db.scalars(
            queryset.where(getattr(self.model, primary_key.key) == lookup)
        ).first()
        if instance is None:
            raise NotFound('No {} matches the given query.'.format(
                self.model.__name__))
        self.check_object_permissions(self.request, instance)
        return instance

    def get_serializer_class(self) -> Any:
        return self.serializer_class

    def get_serializer_context(self) -> dict[str, Any]:
        return {
            'request': self.request,
            'view': self,
            'session': self.request.db,
        }

    def get_serializer(self, *args: Any, **kwargs: Any) -> Any:
        kwargs.setdefault('context', self.get_serializer_context())
        return self.get_serializer_class()(*args, **kwargs)


class ListModelMixin:
    """Publishes a collection of rows."""

    def list(self, request: Request, *args: Any, **kwargs: Any) -> Response:
        queryset = self.filter_queryset(self.get_queryset())
        items = self.get_items(queryset)
        data = paginate(
            request, items,
            lambda page: self.get_serializer(page, many=True).data,
        )
        return Response(data)


class RetrieveModelMixin:
    """Publishes a single row."""

    def retrieve(self, request: Request, *args: Any,
                 **kwargs: Any) -> Response:
        instance = self.get_object()
        return Response(self.get_serializer(instance).data)


class CreateModelMixin:
    """Records a new row."""

    def create(self, request: Request, *args: Any, **kwargs: Any) -> Response:
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)
        self.perform_create(serializer)
        return Response(serializer.data, status=wire.HTTP_201_CREATED)

    def perform_create(self, serializer: Any) -> None:
        serializer.save()


class UpdateModelMixin:
    """Rewrites a row."""

    def update(self, request: Request, *args: Any, **kwargs: Any) -> Response:
        partial = kwargs.pop('partial', False)
        instance = self.get_object()
        serializer = self.get_serializer(instance, data=request.data,
                                         partial=partial)
        serializer.is_valid(raise_exception=True)
        self.perform_update(serializer)
        return Response(serializer.data)

    def partial_update(self, request: Request, *args: Any,
                       **kwargs: Any) -> Response:
        kwargs['partial'] = True
        return self.update(request, *args, **kwargs)

    def perform_update(self, serializer: Any) -> None:
        serializer.save()


class DestroyModelMixin:
    """Removes a row."""

    def destroy(self, request: Request, *args: Any,
                **kwargs: Any) -> Response:
        instance = self.get_object()
        self.perform_destroy(instance)
        return Response(status=wire.HTTP_204_NO_CONTENT)

    def perform_destroy(self, instance: Any) -> None:
        self.request.db.delete(instance)
        self.request.db.commit()


class ViewSetMixin:
    """Binds the methods of a route to the actions of a view set."""

    action_map: Mapping[str, str] = {}
    action: str | None = None

    @classmethod
    def new(cls, **initkwargs: Any) -> Any:
        actions = initkwargs.pop('actions', {})
        instance = cls()
        for key, value in initkwargs.items():
            setattr(instance, key, value)
        instance.action_map = dict(actions)
        for method, action in instance.action_map.items():
            setattr(instance, method, getattr(instance, action))
        instance.setup()
        return instance

    def initialize(self, request: Request) -> None:
        method = request.method.lower()
        if method == 'options':
            self.action = 'metadata'
        else:
            # A HEAD is answered by the handler of a GET, rules and all.
            self.action = self.action_map.get(
                'get' if method == 'head' else method)


class GenericViewSet(ViewSetMixin, GenericAPIView):
    """A view set that reads the rows of one model."""


class ModelViewSet(GenericViewSet, ListModelMixin, RetrieveModelMixin,
                   CreateModelMixin, UpdateModelMixin, DestroyModelMixin):
    """A view set that publishes and writes the rows of one model."""


class ReadOnlyModelViewSet(GenericViewSet, ListModelMixin,
                           RetrieveModelMixin):
    """A view set that only publishes the rows of one model."""


class APIRootView(APIView):
    """The index of the routes a router serves."""

    api_root_dict: Mapping[str, str] = {}

    def get(self, request: Request, *args: Any, **kwargs: Any) -> Response:
        index = request.build_absolute_uri(request.path)
        published = {
            name: urljoin(index, path)
            for name, path in self.api_root_dict.items()
        }
        return Response(published)


def action(detail: bool, methods: Iterable[str] | None = None,
           url_path: str | None = None, **kwargs: Any) -> Any:
    """Mark a method of a view set as a route of its own."""
    methods = [method.lower() for method in (methods or ['get'])]

    def decorator(func: Any) -> Any:
        func.detail = detail
        func.bind_to_methods = methods
        func.url_path = url_path or func.__name__
        func.kwargs = kwargs
        return func

    return decorator
