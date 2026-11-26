"""The generic views the routes are built from.

A collection lists a page of documents, a detail route rewrites one. The
permission is checked before the handler is picked, and ownership is the
route's own rule.
"""

from __future__ import annotations

from app import settings, wire
from app.router import ViewSet
from app.views import View, resolve_dotted_path

HTTP_201_CREATED = wire.HTTP_201_CREATED
HTTP_204_NO_CONTENT = wire.HTTP_204_NO_CONTENT


def pagination_class():
    """The pagination the routes answer with, when one is configured."""
    path = settings.API.get('DEFAULT_PAGINATION_CLASS')
    if not path:
        return None

    return resolve_dotted_path(path)


class GenericAPIView(View):
    """A route bound to one serializer and one model."""

    queryset = None
    serializer_class = None
    lookup_field = 'pk'

    def get_serializer_class(self):
        """The serializer the route renders and reads with."""
        assert self.serializer_class is not None, (
            "'%s' should either include a `serializer_class` attribute, or "
            'override the `get_serializer_class()` method.' %
            type(self).__name__
        )
        return self.serializer_class

    def get_serializer(self, *args, **kwargs):
        """The serializer instance the request is handled with."""
        kwargs.setdefault('context', self.get_serializer_context())
        return self.get_serializer_class()(*args, **kwargs)

    def get_queryset(self):
        """The rows the route works on."""
        assert self.queryset is not None, (
            "'%s' should either include a `queryset` attribute, or override "
            'the `get_queryset()` method.' % type(self).__name__
        )
        return self.queryset

    def filter_queryset(self, results):
        """The rows a filter narrows the query down to."""
        return results

    def paginate_queryset(self, results):
        """The page of results the request names, when pages are configured."""
        pagination = pagination_class()
        if pagination is None:
            return None
        paginator = pagination()
        paginator.page_size = settings.API.get('PAGE_SIZE')
        page = paginator.paginate_queryset(results, self.request, self)
        if page is None:
            return None
        self.paginator = paginator
        return page

    def get_paginated_response(self, results):
        """The envelope a page of results is wrapped in."""
        return self.paginator.get_paginated_response(results)


class ListModelMixin:
    def list(self, request, *args, **kwargs):
        results = list(self.filter_queryset(self.get_queryset()))
        page = self.paginate_queryset(results)
        if page is not None:
            document = self.get_serializer(page, many=True).data
            return self.get_paginated_response(document)

        document = self.get_serializer(results, many=True).data
        return wire.json_response({'results': document, 'unpaginated': True})


class CreateModelMixin:
    def create(self, request, *args, **kwargs):
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)
        self.perform_create(serializer)
        return wire.json_response(serializer.data, status=HTTP_201_CREATED)

    def perform_create(self, serializer):
        serializer.save()


class RetrieveModelMixin:
    def retrieve(self, request, *args, **kwargs):
        instance = self.get_object()
        return wire.json_response(self.get_serializer(instance).data)


class UpdateModelMixin:
    def update(self, request, *args, **kwargs):
        partial = kwargs.pop('partial', False)
        instance = self.get_object()
        serializer = self.get_serializer(instance, data=request.data,
                                         partial=partial)
        serializer.is_valid(raise_exception=True)
        self.perform_update(serializer)
        return wire.json_response(serializer.data)

    def perform_update(self, serializer):
        serializer.save()

    def partial_update(self, request, *args, **kwargs):
        kwargs['partial'] = True
        return self.update(request, *args, **kwargs)


class DestroyModelMixin:
    def destroy(self, request, *args, **kwargs):
        instance = self.get_object()
        self.perform_destroy(instance)
        return wire.no_content()

    def perform_destroy(self, instance):
        instance.delete(self.request.session)


class GenericViewSet(GenericAPIView, ViewSet):
    """A viewset whose verbs map onto the actions it implements."""

    def get_object(self):
        """The row the detail route is addressed at."""
        raise NotImplementedError('get_object() must be implemented.')


class CreateAPIView(CreateModelMixin, GenericAPIView):
    """A route that writes a row."""

    def post(self, request, *args, **kwargs):
        return self.create(request, *args, **kwargs)


class ListCreateAPIView(ListModelMixin, CreateModelMixin, GenericAPIView):
    """A route that lists a page and writes a row."""

    def get(self, request, *args, **kwargs):
        return self.list(request, *args, **kwargs)

    def post(self, request, *args, **kwargs):
        return self.create(request, *args, **kwargs)


class RetrieveUpdateAPIView(RetrieveModelMixin, UpdateModelMixin,
                            GenericAPIView):
    """A route that reads a row and rewrites it."""

    def get(self, request, *args, **kwargs):
        return self.retrieve(request, *args, **kwargs)

    def put(self, request, *args, **kwargs):
        return self.update(request, *args, **kwargs)

    def patch(self, request, *args, **kwargs):
        return self.partial_update(request, *args, **kwargs)


class RetrieveUpdateDestroyAPIView(RetrieveModelMixin, UpdateModelMixin,
                                   DestroyModelMixin, GenericAPIView):
    """A route that reads, rewrites and deletes a row."""

    def get(self, request, *args, **kwargs):
        return self.retrieve(request, *args, **kwargs)

    def put(self, request, *args, **kwargs):
        return self.update(request, *args, **kwargs)

    def patch(self, request, *args, **kwargs):
        return self.partial_update(request, *args, **kwargs)

    def delete(self, request, *args, **kwargs):
        return self.destroy(request, *args, **kwargs)
