"""The tests of the contract the API answers with."""
from app.api.test import APIClient, TestCase
from core.models import Article, Category, Token, get_user_model
from core.urls import reverse

CATEGORIES_URL = reverse('recipe:category-list')


class RequestContractTests(TestCase):
    """The requests the API answers."""

    def setUp(self):
        self.client = APIClient()

    def test_a_collection_answers_json(self):
        res = self.client.get(CATEGORIES_URL)

        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.headers['Content-Type'], 'application/json')
        self.assertEqual(res.headers['Allow'], 'GET, POST, HEAD, OPTIONS')
        self.assertEqual(res.headers['Vary'], 'Accept, Accept-Language')
        self.assertEqual(res.headers['Content-Language'], 'tr')
        self.assertEqual(res.headers['X-Content-Type-Options'], 'nosniff')
        self.assertEqual(res.headers['Referrer-Policy'], 'same-origin')
        self.assertEqual(res.headers['Cross-Origin-Opener-Policy'], 'same-origin')
        self.assertEqual(res.headers['X-Frame-Options'], 'DENY')

    def test_an_unsupported_content_type_is_refused(self):
        user = get_user_model().objects.create_user(
            'staff@hotmail.com', '123qwe', is_staff=True)
        client = APIClient()
        client.force_authenticate(user)
        res = client.post(CATEGORIES_URL, b'name=Python',
                          content_type='application/xml')

        self.assertEqual(res.status_code, 415)
        self.assertEqual(res.data['detail'],
                         'İstekte desteklenmeyen medya tipi: "application/xml".')

    def test_malformed_json_answers_its_parse_error(self):
        user = get_user_model().objects.create_user(
            'staff@hotmail.com', '123qwe', is_staff=True)
        client = APIClient()
        client.force_authenticate(user)
        res = client.post(CATEGORIES_URL, b'{oops', content_type='application/json')

        self.assertEqual(res.status_code, 400)
        self.assertTrue(res.data['detail'].startswith('JSON parse error - '))

    def test_a_body_that_is_not_an_object_answers_400(self):
        user = get_user_model().objects.create_user(
            'staff@hotmail.com', '123qwe', is_staff=True)
        client = APIClient()
        client.force_authenticate(user)
        res = client.post(CATEGORIES_URL, b'["one", "two"]',
                          content_type='application/json')

        self.assertEqual(res.status_code, 400)
        self.assertEqual(res.data['non_field_errors'],
                         ['Geçersiz veri. Sözlük bekleniyordu fakat list geldi. '])

    def test_an_unsatisfiable_accept_is_refused(self):
        res = self.client.get(CATEGORIES_URL, headers={'Accept': 'text/plain'})

        self.assertEqual(res.status_code, 406)
        self.assertEqual(res.data['detail'],
                         'İsteğe ait Accept başlık bilgisi yanıt verilecek '
                         'başlık bilgileri arasında değil.')

    def test_an_empty_accept_is_refused(self):
        res = self.client.get(CATEGORIES_URL, headers={'Accept': ''})

        self.assertEqual(res.status_code, 406)

    def test_the_acceptable_types_answer(self):
        for accept in ('*/*', 'application/*', 'application/json, text/plain'):
            res = self.client.get(CATEGORIES_URL, headers={'Accept': accept})
            self.assertEqual(res.status_code, 200, accept)

    def test_the_charset_of_an_accept_does_not_block_it(self):
        res = self.client.get(CATEGORIES_URL,
                              headers={'Accept': 'application/json; charset=utf-8'})

        self.assertEqual(res.status_code, 200)

    def test_the_quality_of_an_accept_does_not_refuse_it(self):
        res = self.client.get(CATEGORIES_URL,
                              headers={'Accept': 'application/json;q=0.1'})

        self.assertEqual(res.status_code, 200)

    def test_an_unknown_format_answers_404(self):
        res = self.client.get('/api/recipe/categories.xml/')

        self.assertEqual(res.status_code, 404)
        self.assertEqual(res.data['detail'], 'Bulunamadı.')

    def test_a_known_format_answers(self):
        res = self.client.get('/api/recipe/categories.json/')

        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.headers['Content-Type'], 'application/json')

    def test_the_format_of_a_query_parameter_answers(self):
        res = self.client.get('{}?format=json'.format(CATEGORIES_URL))

        self.assertEqual(res.status_code, 200)

    def test_an_indent_pretty_prints_the_answer(self):
        res = self.client.get(CATEGORIES_URL,
                              headers={'Accept': 'application/json; indent=4'})

        self.assertIn('\n    {', res.text)
        self.assertIn('\n        "id"', res.text)

    def test_a_zero_indent_stays_compact(self):
        res = self.client.get(CATEGORIES_URL,
                              headers={'Accept': 'application/json; indent=0'})

        self.assertNotIn('\n    "', res.text)

    def test_a_trailing_slash_is_redirected(self):
        res = self.client.get('/api/recipe/categories')

        self.assertEqual(res.status_code, 301)
        self.assertEqual(res.headers['Location'], '/api/recipe/categories/')
        self.assertEqual(res.content, b'')

    def test_a_trailing_slash_keeps_the_query_string(self):
        res = self.client.get('/api/recipe/categories?search=x')

        self.assertEqual(res.status_code, 301)
        self.assertEqual(res.headers['Location'], '/api/recipe/categories/?search=x')

    def test_an_unimplemented_method_names_the_method(self):
        user = get_user_model().objects.create_user(
            'staff@hotmail.com', '123qwe', is_staff=True)
        client = APIClient()
        client.force_authenticate(user)
        res = client.delete(CATEGORIES_URL)

        self.assertEqual(res.status_code, 405)
        self.assertEqual(res.data['detail'], '"DELETE" metoduna izin verilmiyor.')

    def test_an_anonymous_request_answers_401_before_405(self):
        res = self.client.delete(CATEGORIES_URL)

        self.assertEqual(res.status_code, 401)

    def test_the_details_answer_english_when_the_client_prefers_it(self):
        res = self.client.get(CATEGORIES_URL,
                              headers={'Accept-Language': 'de;q=1.0, en-US;q=0.8'})

        self.assertEqual(res.headers['Content-Language'], 'en')
        res = self.client.get(CATEGORIES_URL, headers={
            'Accept': 'text/plain', 'Accept-Language': 'en'})
        self.assertEqual(res.data['detail'],
                         'Could not satisfy the request Accept header.')

    def test_the_not_found_pages_carry_the_headers(self):
        res = self.client.get('/api/recipe/nothing/')

        self.assertEqual(res.status_code, 404)
        self.assertEqual(res.headers['X-Content-Type-Options'], 'nosniff')
        self.assertEqual(res.headers['Vary'], 'Accept-Language')
        self.assertEqual(res.headers['Content-Language'], 'tr')


class AuthenticationContractTests(TestCase):
    """The tokens the requests authenticate with."""

    def setUp(self):
        self.client = APIClient()
        self.user = get_user_model().objects.create_user(
            'active@hotmail.com', '123qwe', is_active=True)
        self.inactive = get_user_model().objects.create_user(
            'inactive@hotmail.com', '123qwe')
        self.active_token = Token.get_or_create(user=self.user)[0]
        self.inactive_token = Token.get_or_create(user=self.inactive)[0]

    def test_a_token_header_authenticates(self):
        res = self.client.get(reverse('recipe:message-list'),
                              headers={'Authorization': 'Token {}'.format(
                                  self.active_token.key)})

        self.assertEqual(res.status_code, 200)

    def test_a_bearer_header_does_not_authenticate(self):
        res = self.client.get(reverse('recipe:message-list'),
                              headers={'Authorization': 'Bearer {}'.format(
                                  self.active_token.key)})

        self.assertEqual(res.status_code, 401)

    def test_a_header_without_credentials_is_refused(self):
        res = self.client.get(reverse('recipe:message-list'),
                              headers={'Authorization': 'Token'})

        self.assertEqual(res.status_code, 401)
        self.assertEqual(res.data['detail'],
                         'Geçersiz token başlığı. Kimlik bilgileri eksik.')

    def test_an_unknown_token_is_refused(self):
        res = self.client.get(reverse('recipe:message-list'),
                              headers={'Authorization': 'Token nonsense'})

        self.assertEqual(res.status_code, 401)
        self.assertEqual(res.data['detail'], 'Geçersiz simge.')

    def test_an_inactive_user_is_refused(self):
        res = self.client.get(reverse('recipe:message-list'),
                              headers={'Authorization': 'Token {}'.format(
                                  self.inactive_token.key)})

        self.assertEqual(res.status_code, 401)
        self.assertEqual(res.data['detail'], 'Kullanıcı aktif değil ya da silinmiş')

    def test_a_session_cookie_never_authenticates(self):
        import json
        from urllib.parse import quote

        self.client.credentials()
        res = self.client.get(reverse('recipe:message-list'), headers={
            'Cookie': 'session={}'.format(
                quote(json.dumps({'token': self.active_token.key})))})

        self.assertEqual(res.status_code, 401)


class PaginationContractTests(TestCase):
    """The pagination of the collections outside the tests of the site."""

    def setUp(self):
        self.app = __import__('flask', fromlist=['current_app']).current_app
        self.client = APIClient()
        self.user = get_user_model().objects.create_user(
            'writer@hotmail.com', '123qwe', is_active=True)
        for index in range(30):
            Article.objects.create(
                user=self.user, title='Article {}'.format(index),
                title_h1='Article', is_active=True)

    def test_a_collection_is_paginated_outside_testing(self):
        self.app.config['TESTING'] = False
        try:
            res = self.client.get(reverse('recipe:article-list'))
        finally:
            self.app.config['TESTING'] = True

        self.assertEqual(res.status_code, 200)
        self.assertEqual(list(res.data.keys()),
                         ['count', 'first_page', 'last_page', 'next',
                          'previous', 'last_page_number', 'current_page',
                          'results'])
        self.assertEqual(res.data['count'], 30)
        self.assertEqual(len(res.data['results']), 27)
        self.assertEqual(res.data['current_page'], 1)
        self.assertEqual(res.data['next'], '/api/recipe/articles/?page=2')

    def test_a_page_past_the_end_answers_404(self):
        self.app.config['TESTING'] = False
        try:
            res = self.client.get('{}?page=99'.format(reverse('recipe:article-list')))
        finally:
            self.app.config['TESTING'] = True

        self.assertEqual(res.status_code, 404)
        self.assertEqual(res.data['detail'], 'Geçersiz sayfa.')

    def test_the_last_page_is_asked_for_by_name(self):
        self.app.config['TESTING'] = False
        try:
            res = self.client.get('{}?page=last'.format(reverse('recipe:article-list')))
        finally:
            self.app.config['TESTING'] = True

        self.assertEqual(res.data['current_page'], 2)

    def test_a_list_under_testing_is_a_plain_array(self):
        res = self.client.get(reverse('recipe:article-list'))

        self.assertEqual(res.status_code, 200)
        self.assertIsInstance(res.data, list)
        self.assertEqual(len(res.data), 30)


class OptionsContractTests(TestCase):
    """The metadata an OPTIONS request answers with."""

    def setUp(self):
        self.client = APIClient()
        self.staff = get_user_model().objects.create_user(
            'staff@hotmail.com', '123qwe', is_staff=True)

    def test_the_metadata_of_a_collection(self):
        self.client.force_authenticate(self.staff)
        res = self.client.options(reverse('recipe:category-list'))

        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.data['name'], 'Category List')
        self.assertEqual(res.data['description'], 'The categories of the site.')
        self.assertEqual(res.data['renders'], ['application/json', 'text/html'])
        self.assertIn('POST', res.data['actions'])

    def test_the_metadata_of_an_article_view_parses_multipart_first(self):
        self.client.force_authenticate(self.staff)
        res = self.client.options(reverse('recipe:article-list'))

        self.assertEqual(res.data['parses'],
                         ['multipart/form-data',
                          'application/x-www-form-urlencoded',
                          'application/json'])

    def test_the_metadata_of_the_token_view(self):
        res = self.client.options(reverse('user:token'))

        self.assertEqual(res.data['name'], 'Create Token')
        self.assertEqual(res.data['parses'],
                         ['application/x-www-form-urlencoded',
                          'multipart/form-data', 'application/json'])
        self.assertEqual(sorted(res.data['actions']['POST']),
                         ['email', 'password'])

    def test_the_metadata_of_the_api_root(self):
        res = self.client.options(reverse('recipe:api-root'))

        self.assertEqual(res.data['name'], 'API Root')
        self.assertEqual(res.data['description'],
                         'The default basic root view for DefaultRouter')

    def test_a_detail_names_the_fields_of_a_row_a_writer_may_write(self):
        self.client.force_authenticate(self.staff)
        category = Category.objects.create(
            user=self.staff, name='The category of the test',
            title='The category of the test', short_name='the-test')
        res = self.client.options(
            reverse('recipe:category-detail', args=[category.id]))

        self.assertEqual(res.data['name'], 'Category Instance')
        self.assertIn('PUT', res.data['actions'])
        self.assertIn('name', res.data['actions']['PUT'])

    def test_the_actions_follow_the_default_permissions_of_the_view(self):
        reader = get_user_model().objects.create_user(
            'reader@hotmail.com', '123qwe')
        self.client.force_authenticate(reader)
        res = self.client.options(reverse('recipe:category-list'))

        self.assertEqual(res.status_code, 200)
        self.assertIn('actions', res.data)

    def test_an_anonymous_options_is_refused(self):
        res = self.client.options(reverse('recipe:category-list'))

        self.assertEqual(res.status_code, 401)


class ApiRootContractTests(TestCase):
    """The documents that point at every collection of the API."""

    def setUp(self):
        self.client = APIClient()

    def test_the_recipe_root_names_its_collections(self):
        res = self.client.get('/api/recipe/')

        self.assertEqual(res.status_code, 200)
        self.assertEqual(sorted(res.data.keys()),
                         ['articles', 'categories', 'comments', 'messages',
                          'sliders'])
        self.assertEqual(res.data['categories'],
                         'http://testserver/api/recipe/categories/')

    def test_the_admin_root_names_its_collections(self):
        res = self.client.get('/api/user/admin/')

        self.assertEqual(res.status_code, 200)
        self.assertEqual(sorted(res.data.keys()), ['page-visits', 'users'])


class NegotiationOrderContractTests(TestCase):
    """The renderer of a request is chosen before anything else of the view."""

    def setUp(self):
        self.client = APIClient()

    def test_the_renderer_beats_the_authentication(self):
        for path in ('/api/recipe/messages/', '/api/user/me/', '/api/recipe/'):
            res = self.client.get(path, headers={'Accept': 'text/plain'})
            self.assertEqual(res.status_code, 406, path)

    def test_the_format_beats_the_authentication(self):
        res = self.client.get('/api/recipe/messages.xml/')

        self.assertEqual(res.status_code, 404)

    def test_the_token_view_negotiates_before_its_authentication(self):
        res = self.client.post('/api/user/token/', {'email': 'a@b.com'},
                              format='json',
                              headers={'Accept': 'text/plain'})

        self.assertEqual(res.status_code, 406)
