"""The page envelope a collection is published in."""

import re
from math import ceil
from typing import Any, Callable, Iterable, Sequence
from urllib.parse import parse_qs, urlencode, urlparse, urlunparse

from app import settings
from app.wire import NotFound


def replace_query_param(url: str, key: str, value: Any) -> str:
    """Return ``url`` with ``key`` set to ``value``."""
    parts = urlparse(url)
    query = parse_qs(parts.query, keep_blank_values=True)
    query[key] = [str(value)]
    return urlunparse(parts._replace(query=urlencode(query, doseq=True)))


def remove_query_param(url: str, key: str) -> str:
    """Return ``url`` without ``key``."""
    parts = urlparse(url)
    query = parse_qs(parts.query, keep_blank_values=True)
    query.pop(key, None)
    return urlunparse(parts._replace(query=urlencode(query, doseq=True)))


class CustomPagination:
    """Cuts a collection into pages and names the links between them."""

    page_query_param = 'page'
    last_page_strings = ('last',)
    invalid_page_message = 'Geçersiz sayfa.'

    def __init__(self, page_size: int):
        self.page_size = page_size
        self.count = 0
        self.num_pages = 1
        self.current_page = 1
        self.request: Any = None

    def paginate_queryset(self, request: Any,
                          items: Iterable[Any]) -> list[Any]:
        """Return the rows of the page that was asked for."""
        self.request = request
        items = list(items)
        self.count = len(items)
        self.num_pages = max(1, ceil(self.count / self.page_size))

        page_number = request.query_params.get(self.page_query_param) or 1
        if page_number in self.last_page_strings:
            page_number = self.num_pages
        try:
            page_number = int(page_number)
        except (TypeError, ValueError):
            raise NotFound(self.invalid_page_message)
        if page_number < 1 or page_number > self.num_pages:
            raise NotFound(self.invalid_page_message)

        self.current_page = page_number
        offset = (page_number - 1) * self.page_size
        return items[offset:offset + self.page_size]

    def get_next_link(self) -> str | None:
        if self.current_page >= self.num_pages:
            return None
        url = self.request.build_absolute_uri()
        return replace_query_param(url, self.page_query_param,
                                   self.current_page + 1)

    def get_previous_link(self) -> str | None:
        if self.current_page <= 1:
            return None
        url = self.request.build_absolute_uri()
        page_number = self.current_page - 1
        if page_number == 1:
            return remove_query_param(url, self.page_query_param)
        return replace_query_param(url, self.page_query_param, page_number)

    def get_paginated_data(self, data: Sequence[Any]) -> dict[str, Any]:
        """Wrap the rendered rows of a page in the envelope."""
        next_link = self.get_next_link()
        previous_link = self.get_previous_link()

        if next_link:
            next_link = '/{}'.format(next_link.split('/', 3)[-1])
        if previous_link:
            previous_link = '/{}'.format(previous_link.split('/', 3)[-1])

        first_page = re.sub(
            r'\?page=\d+', '', previous_link) if previous_link else None
        last_page = re.sub(
            r'\?page=\d+', '?page={}'.format(
                self.num_pages
            ), next_link) if next_link else None

        return {
            'count': self.count,
            'first_page': first_page,
            'last_page': last_page,
            'next': next_link,
            'previous': previous_link,
            'last_page_number': self.num_pages,
            'current_page': self.current_page,
            'results': data,
        }


def paginate(request: Any, items: Iterable[Any],
             render: Callable[[Sequence[Any]], Any]) -> dict[str, Any]:
    """Publish a collection, a page at a time when a page size is configured.

    ``render`` is handed the rows of the page and returns the documents they
    are published as.
    """
    page_size = settings.API.get('PAGE_SIZE')
    if page_size is None:
        return {'results': render(list(items)), 'unpaginated': True}

    paginator = CustomPagination(page_size)
    page = paginator.paginate_queryset(request, items)
    return paginator.get_paginated_data(render(page))
