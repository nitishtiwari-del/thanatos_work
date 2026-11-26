"""Pagination of the collections of the API."""
from urllib.parse import parse_qsl, urlencode, urlsplit, urlunsplit

from app.api.exceptions import NotFound
from app.i18n import gettext


def _query_items(url):
    """Return the query parameters of ``url``, sorted by key."""
    scheme, netloc, path, query, fragment = urlsplit(url)
    params = sorted(
        ((k, v) for k, v in parse_qsl(query, keep_blank_values=True)),
        key=lambda item: item[0])
    return scheme, netloc, path, params, fragment


def replace_query_param(url, key, val):
    """Return ``url`` with the ``key`` parameter set to ``val``."""
    scheme, netloc, path, params, fragment = _query_items(url)
    params = [(k, v) for k, v in params if k != key]
    params.append((key, str(val)))
    return urlunsplit((scheme, netloc, path, urlencode(params), fragment))


def remove_query_param(url, key):
    """Return ``url`` without the ``key`` parameter."""
    scheme, netloc, path, params, fragment = _query_items(url)
    params = [(k, v) for k, v in params if k != key]
    return urlunsplit((scheme, netloc, path, urlencode(params), fragment))


class InvalidPage(Exception):
    """Raised when a client asks for a page that does not exist."""


class Paginator:
    """Splits a list of objects into pages of ``per_page`` items."""

    def __init__(self, object_list, per_page):
        self.object_list = object_list
        self.per_page = per_page
        self._num_pages = None

    def __len__(self):
        return len(self.page_range)

    @property
    def count(self):
        """Return the number of objects the paginator pages."""
        if hasattr(self.object_list, 'count'):
            try:
                return self.object_list.count()
            except TypeError:
                pass
        return len(self.object_list)

    @property
    def num_pages(self):
        """Return the number of pages, at least one."""
        if self._num_pages is not None:
            return self._num_pages

        if self.count == 0:
            hits = 1
        elif self.count > 0 and self.per_page is not None:
            hits = (self.count + self.per_page - 1) // self.per_page
        else:
            hits = 0
        self._num_pages = max(1, hits)
        return self._num_pages

    @property
    def page_range(self):
        """Return the numbers of the pages."""
        return range(1, self.num_pages + 1)

    def validate_number(self, number):
        """Return ``number`` when it names a page, raise ``InvalidPage`` else."""
        try:
            number = int(number)
        except (TypeError, ValueError):
            raise InvalidPage('That page number is not an integer')

        if number < 1:
            raise InvalidPage('That page number is less than 1')

        if number > self.num_pages:
            raise InvalidPage('That page number is empty')

        return number

    def page(self, number):
        """Return the page ``number``."""
        number = self.validate_number(number)

        if number == self.num_pages:
            bottom = (number - 1) * self.per_page
            top = self.count
        else:
            bottom = (number - 1) * self.per_page
            top = bottom + self.per_page

        return _Page(self.object_list[bottom:top], number, self)


class _Page:
    """A single page of a :class:`Paginator`."""

    def __init__(self, object_list, number, paginator):
        self.object_list = object_list
        self.number = number
        self.paginator = paginator

    def __len__(self):
        return len(self.object_list)

    def __iter__(self):
        return iter(self.object_list)

    def __getitem__(self, index):
        return self.object_list[index]

    def has_next(self):
        return self.number < self.paginator.num_pages

    def has_previous(self):
        return self.number > 1

    def has_other_pages(self):
        return self.has_next() or self.has_previous()

    def next_page_number(self):
        if not self.has_next():
            raise InvalidPage('That page number is empty')
        return self.number + 1

    def previous_page_number(self):
        if not self.has_previous():
            raise InvalidPage('That page number is less than 1')
        return self.number - 1

    def __repr__(self):
        return '<Page {} of {}>'.format(self.number, self.paginator.num_pages)


class BasePagination:
    """Base of every pagination class."""

    def paginate_queryset(self, queryset, request, view=None):
        raise NotImplementedError('paginate_queryset() must be implemented')

    def get_paginated_response(self, data):
        raise NotImplementedError('get_paginated_response() must be implemented')


class PageNumberPagination(BasePagination):
    """Pages a collection with the ``page`` query parameter."""

    page_size = 27
    page_query_param = 'page'
    page_size_query_param = None
    last_page_strings = ('last',)
    count_query_param = None

    def __init__(self, page_size=None, page_size_query_param=None):
        if page_size is not None:
            self.page_size = page_size
        if page_size_query_param is not None:
            self.page_size_query_param = page_size_query_param

    def get_page_size(self, request):
        """Return the number of items of a page."""
        if self.page_size_query_param:
            try:
                return max(1, int(request.query_params[self.page_size_query_param]))
            except (KeyError, ValueError):
                pass
        return self.page_size

    def paginate_queryset(self, queryset, request, view=None):
        """Return the items of the page the request asks for."""
        page_size = self.get_page_size(request)
        if not page_size:
            return None

        paginator = Paginator(queryset, page_size)
        number = request.query_params.get(self.page_query_param, 1)

        try:
            if number in self.last_page_strings:
                number = paginator.num_pages
            page = paginator.page(number)
        except InvalidPage:
            raise NotFound(gettext('Invalid page.'))

        self.request = request
        self.page = page
        self.paginator = paginator

        if paginator.num_pages == 1 and not self.count_query_param:
            return list(page.object_list)

        return list(page.object_list)

    def get_next_link(self):
        """Return the link of the next page, ``None`` on the last."""
        if not self.page.has_next():
            return None

        url = self.request.url
        page_number = self.page.next_page_number()
        return replace_query_param(url, self.page_query_param, page_number)

    def get_previous_link(self):
        """Return the link of the previous page, ``None`` on the first."""
        if not self.page.has_previous():
            return None

        url = self.request.url
        page_number = self.page.previous_page_number()
        if page_number == 1:
            return remove_query_param(url, self.page_query_param)
        return replace_query_param(url, self.page_query_param, page_number)

    def get_paginated_response(self, data):
        """Return the answer of a page."""
        return {
            'count': self.page.paginator.count,
            'next': self.get_next_link(),
            'previous': self.get_previous_link(),
            'results': data,
        }

    def get_paginated_response_schema(self, schema):
        return {
            'type': 'object',
            'properties': {
                'count': {'type': 'integer', 'example': 123},
                'next': {'type': 'string', 'nullable': True, 'format': 'uri', 'example': 'http://api.example.org/accounts/?page=4'},
                'previous': {'type': 'string', 'nullable': True, 'format': 'uri', 'example': 'http://api.example.org/accounts/?page=2'},
                'results': schema,
            },
        }
