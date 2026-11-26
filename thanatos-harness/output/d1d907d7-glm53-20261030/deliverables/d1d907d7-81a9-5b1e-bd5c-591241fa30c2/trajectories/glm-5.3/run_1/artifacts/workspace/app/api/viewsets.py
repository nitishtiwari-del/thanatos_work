"""The view sets the collections of the API answer with."""
from app.api.response import Response
from app.api.views import GenericAPIView, ListModelMixin


class ViewSetMixin:
    """Binds the methods of a view set to the actions of its routes."""

    @classmethod
    def as_view(cls, actions=None, **initkwargs):
        """Return the callable a route of the view set answers with."""
        if actions is None:
            actions = {}

        def view(*args, **kwargs):
            self = cls(**initkwargs)
            self.action_map = actions

            for method, action in actions.items():
                handler = getattr(self, action)
                setattr(self, method, handler)

            return self.dispatch(*args, **kwargs)

        view.cls = cls
        view.initkwargs = initkwargs
        view.actions = actions
        view.__doc__ = cls.__doc__
        view.__name__ = cls.__name__
        return view

    def dispatch(self, *args, **kwargs):
        """Answer a request with the handler of the action of its route."""
        return super().dispatch(*args, **kwargs)

    def initialize_request(self, request, *args, **kwargs):
        """Return the request the view set works with, naming its action."""
        request = super().initialize_request(request, *args, **kwargs)
        method = request.method.lower()
        if method == 'options':
            # The metadata of a view is not one of its explicit actions.
            self.action = 'metadata'
        else:
            self.action = self.action_map.get(method) if self.action_map else None
        return request

    def get_permissions(self):
        """Return the permissions the action of the request asks for."""
        by_action = getattr(self, 'permission_classes_by_action', None)
        if by_action and self.action in by_action:
            permission_classes = by_action[self.action]
        else:
            permission_classes = self.permission_classes
        return [permission() for permission in permission_classes]

    def get_serializer_class(self):
        """Return the serializer the action of the request renders with."""
        by_action = getattr(self, 'serializer_classes_by_action', None)
        if by_action and self.action in by_action:
            return by_action[self.action]
        return self.serializer_class

    @classmethod
    def get_extra_actions(cls):
        """Return the actions the view set routes itself."""
        actions = []
        for name, method in vars(cls).items():
            if not callable(method) or isinstance(method, type):
                continue
            detail = getattr(method, 'detail', None)
            if detail is None:
                continue
            actions.append(method)
        return actions


def action(methods=None, detail=True, url_path=None, url_name=None,
           serializer_class=None, permission_classes=None, **kwargs):
    """Mark a method of a view set as a route of its own."""

    def decorator(func):
        func.detail = detail
        func.methods = [method.lower() for method in (methods or ['get'])]
        func.url_path = url_path or func.__name__.replace('_', '-')
        func.url_name = url_name or func.__name__.replace('_', '-')
        func.kwargs = kwargs
        if serializer_class is not None:
            func.serializer_class = serializer_class
        if permission_classes is not None:
            func.permission_classes = permission_classes
        return func

    return decorator


class ViewSet(ViewSetMixin, GenericAPIView):
    """A view set of the API."""


class GenericViewSet(ViewSet):
    """A view set that answers with the rows of a model."""


class CreateModelMixin:
    """Creates the row a request describes."""

    def create(self, request, *args, **kwargs):
        """Create the row the request describes."""
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)
        self.perform_create(serializer)
        return Response(serializer.data, status=201)

    def perform_create(self, serializer):
        """Save the row the request describes."""
        serializer.save()


class RetrieveModelMixin:
    """Answers with the row a request addresses."""

    def retrieve(self, request, *args, **kwargs):
        """Answer with the row the request addresses."""
        instance = self.get_object()
        serializer = self.get_serializer(instance)
        return Response(serializer.data)


class UpdateModelMixin:
    """Updates the row a request addresses."""

    def update(self, request, *args, **kwargs):
        """Update the row the request addresses."""
        instance = self.get_object()
        serializer = self.get_serializer(instance, data=request.data)
        serializer.is_valid(raise_exception=True)
        self.perform_update(serializer)
        return Response(serializer.data)

    def partial_update(self, request, *args, **kwargs):
        """Update part of the row the request addresses."""
        instance = self.get_object()
        serializer = self.get_serializer(instance, data=request.data, partial=True)
        serializer.is_valid(raise_exception=True)
        self.perform_update(serializer)
        return Response(serializer.data)

    def perform_update(self, serializer):
        """Save the row the request describes."""
        serializer.save()


class DestroyModelMixin:
    """Deletes the row a request addresses."""

    def destroy(self, request, *args, **kwargs):
        """Delete the row the request addresses."""
        instance = self.get_object()
        self.perform_destroy(instance)
        return Response(status=204)

    def perform_destroy(self, instance):
        """Delete the row the request addresses."""
        instance.delete()


class ModelViewSet(ListModelMixin, CreateModelMixin, RetrieveModelMixin,
                    UpdateModelMixin, DestroyModelMixin, GenericViewSet):
    """A view set that answers with every row the client may reach."""


__all__ = [
    'action', 'CreateModelMixin', 'DestroyModelMixin', 'GenericViewSet',
    'ListModelMixin', 'ModelViewSet', 'RetrieveModelMixin', 'UpdateModelMixin',
    'ViewSet', 'ViewSetMixin',
]
