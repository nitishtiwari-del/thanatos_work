"""The pagination of the collections of the API."""
from app.api.pagination import (PageNumberPagination, remove_query_param,
                                replace_query_param)


class CustomPagination(PageNumberPagination):
    """Answers with the page of a collection and the links of its pages."""

    page_size = 27

    def get_paginated_response(self, data):
        """Return the page of a collection, with the links of its pages."""
        current_page_number = self.page.number
        next_link = self.get_next_link()
        previous_link = self.get_previous_link()

        if next_link:
            next_link = '/{}'.format(next_link.split('/', 3)[-1])
        if previous_link:
            previous_link = '/{}'.format(previous_link.split('/', 3)[-1])

        first_page = remove_query_param(previous_link, self.page_query_param) \
            if previous_link else None
        last_page = replace_query_param(
            next_link, self.page_query_param,
            self.page.paginator.num_pages) if next_link else None

        return {
            'count': self.page.paginator.count,
            'first_page': first_page,
            'last_page': last_page,
            'next': next_link,
            'previous': previous_link,
            'last_page_number': self.page.paginator.num_pages,
            'current_page': current_page_number,
            'results': data,
        }
