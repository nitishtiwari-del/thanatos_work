"""The tests of the pagination of the collections."""
from app import settings
from app.api.pagination import (InvalidPage, Paginator, remove_query_param,
                               replace_query_param)
from app.api.test import TestCase
from core.pagination import CustomPagination


class PaginatorTests(TestCase):
    """The paginator of a collection."""

    def test_a_page_of_a_list(self):
        paginator = Paginator(list(range(1, 31)), 10)

        self.assertEqual(paginator.count, 30)
        self.assertEqual(paginator.num_pages, 3)
        self.assertEqual(len(paginator.page(2)), 10)
        self.assertTrue(paginator.page(2).has_next())
        self.assertTrue(paginator.page(2).has_previous())
        self.assertEqual(paginator.page(3).next_page_number()
                         if paginator.page(3).has_next() else None, None)
        self.assertEqual(paginator.page(2).next_page_number(), 3)
        self.assertEqual(paginator.page(2).previous_page_number(), 1)
        self.assertEqual(list(paginator.page(1)), [1, 2, 3, 4, 5, 6, 7, 8, 9, 10])
        self.assertEqual(paginator.page(1)[3], 4)

    def test_a_number_of_a_page_is_validated(self):
        paginator = Paginator(list(range(1, 6)), 10)

        self.assertEqual(paginator.num_pages, 1)
        for number in ('x', 0, -1, 9):
            with self.assertRaises(InvalidPage):
                paginator.validate_number(number)

    def test_an_empty_collection_has_a_page(self):
        paginator = Paginator([], 10)

        self.assertEqual(paginator.num_pages, 1)
        self.assertEqual(paginator.count, 0)

    def test_the_links_of_a_page_rewrite_one_parameter(self):
        self.assertEqual(
            replace_query_param('http://x/articles/?search=a&page=1', 'page', '2'),
            'http://x/articles/?search=a&page=2')
        self.assertEqual(
            remove_query_param('http://x/articles/?search=a&page=1', 'page'),
            'http://x/articles/?search=a')
        self.assertEqual(
            replace_query_param('http://x/articles/#frag', 'a', '3'),
            'http://x/articles/?a=3#frag')


class CustomPaginationTests(TestCase):
    """The links the pagination of the site answers with."""

    def setUp(self):
        class Request:
            url = 'http://testserver/api/recipe/articles/?search=x&page=2'
            query_params = {'page': '2'}

        self.pagination = CustomPagination(page_size=10)
        self.pagination.request = Request
        self.pagination.page = Paginator(list(range(1, 31)), 10).page(2)
        self.pagination.paginator = self.pagination.page.paginator

    def test_the_answer_names_every_page(self):
        data = self.pagination.get_paginated_response([1, 2])

        self.assertEqual(list(data.keys()),
                         ['count', 'first_page', 'last_page', 'next',
                          'previous', 'last_page_number', 'current_page',
                          'results'])
        self.assertEqual(data['count'], 30)
        self.assertEqual(data['current_page'], 2)
        self.assertEqual(data['last_page_number'], 3)
        self.assertEqual(data['next'], '/api/recipe/articles/?search=x&page=3')
        self.assertEqual(data['previous'], '/api/recipe/articles/?search=x')
        self.assertEqual(data['first_page'], '/api/recipe/articles/?search=x')
        self.assertEqual(data['last_page'], '/api/recipe/articles/?search=x&page=3')

    def test_the_page_size_of_the_site(self):
        from app.settings import get_config

        self.assertEqual(get_config()['PAGE_SIZE'], 27)
        self.assertEqual(CustomPagination.page_size, 27)
