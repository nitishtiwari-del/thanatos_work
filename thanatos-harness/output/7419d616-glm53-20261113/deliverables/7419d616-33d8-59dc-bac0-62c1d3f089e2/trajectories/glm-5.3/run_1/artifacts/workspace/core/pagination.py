"""The page envelope the collections answer with."""

from __future__ import annotations

import re
from urllib.parse import parse_qs, urlencode, urlsplit, urlunsplit

from app import exceptions, translation, wire

PAGE_RE = re.compile(r'\?page=\d+')
LAST_PAGE = 'last'
INVALID_PAGE_MESSAGE = 'Invalid page.'


class Page:
    """One page of a numbered collection."""

    def __init__(self, results, number, count, number_of_pages):
        self.results = results
        self.number = number
        self.count = count
        self.number_of_pages = number_of_pages

    def has_next(self):
        return self.number < self.number_of_pages

    def has_previous(self):
        return self.number > 1

    def next_page_number(self):
        return self.number + 1

    def previous_page_number(self):
        return self.number - 1


class CustomPagination:
    """A numbered page envelope, ``PAGE_SIZE`` rows to a page.

    The page is read from the ``page`` query parameter, ``last`` selecting the
    final one. A non-numeric or out of range page is
    ``404 {"detail": "Geçersiz sayfa."}``. An empty collection still reports a
    single page.
    """

    page_size = None
    page_query_param = 'page'

    def paginate_queryset(self, results, request, view=None):
        """The page the request asks for, or ``None`` with no page size."""
        if not self.page_size:
            return None

        self.request = request
        self.base_url = request.build_absolute_uri()

        count = len(results)
        number_of_pages = max(
            (count + self.page_size - 1) // self.page_size, 1)

        page_number = self.get_page_number(request, number_of_pages)
        start = (page_number - 1) * self.page_size
        self.page = Page(results[start:start + self.page_size],
                         page_number, count, number_of_pages)
        return self.page.results

    def get_page_number(self, request, number_of_pages):
        """The page the request names, the first when it names none.

        An empty value names the first page, as the retired stack read it,
        and ``last`` the final one; anything else that is not a page
        number is the invalid page.
        """
        value = request.query_params.get(self.page_query_param) or 1
        if value == LAST_PAGE:
            return number_of_pages
        try:
            number = int(value)
        except (TypeError, ValueError):
            raise exceptions.NotFound(
                translation.gettext(INVALID_PAGE_MESSAGE)
            )
        if number < 1 or number > number_of_pages:
            raise exceptions.NotFound(
                translation.gettext(INVALID_PAGE_MESSAGE)
            )
        return number

    def get_next_link(self):
        """The link to the following page, path-relative."""
        if not self.page.has_next():
            return None
        return replace_query_param(
            self.base_url, self.page_query_param,
            self.page.next_page_number()
        )

    def get_previous_link(self):
        """The link to the page before, path-relative."""
        if not self.page.has_previous():
            return None
        number = self.page.previous_page_number()
        if number == 1:
            return remove_query_param(self.base_url, self.page_query_param)
        return replace_query_param(self.base_url, self.page_query_param,
                                   number)

    def get_paginated_response(self, results):
        """The envelope a page is wrapped in."""
        next_link = self.get_next_link()
        previous_link = self.get_previous_link()

        if next_link:
            next_link = '/' + next_link.split('/', 3)[-1]
        if previous_link:
            previous_link = '/' + previous_link.split('/', 3)[-1]

        first_page = PAGE_RE.sub('', previous_link) if previous_link else None
        last_page = (PAGE_RE.sub(
            '?page={}'.format(self.page.number_of_pages), next_link
        ) if next_link else None)

        return wire.json_response({
            'count': self.page.count,
            'first_page': first_page,
            'last_page': last_page,
            'next': next_link,
            'previous': previous_link,
            'last_page_number': self.page.number_of_pages,
            'current_page': self.page.number,
            'results': results,
        })


def replace_query_param(url, name, value):
    """The URL with one parameter replaced, the order the request put the
    pairs in kept and a new pair appended last."""
    scheme, netloc, path, query, fragment = urlsplit(url)
    params = parse_qs(query, keep_blank_values=True)
    params[name] = [str(value)]
    return urlunsplit((
        scheme, netloc, path, urlencode(params, doseq=True), fragment
    ))


def remove_query_param(url, name):
    """The URL with one parameter removed."""
    scheme, netloc, path, query, fragment = urlsplit(url)
    params = parse_qs(query, keep_blank_values=True)
    params.pop(name, None)
    return urlunsplit((
        scheme, netloc, path, urlencode(params, doseq=True), fragment
    ))
