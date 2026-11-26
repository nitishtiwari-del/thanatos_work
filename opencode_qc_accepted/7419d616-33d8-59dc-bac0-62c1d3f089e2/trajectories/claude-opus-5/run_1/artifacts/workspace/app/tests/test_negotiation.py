"""Content negotiation: the suffix, the format and the Accept header."""

import pytest

CATEGORIES_URL = '/api/recipe/categories/'


def test_json_is_the_default(client):
    res = client.get(CATEGORIES_URL)

    assert res.headers['content-type'] == 'application/json'
    assert res.headers['vary'] == 'Accept, Accept-Language'


@pytest.mark.parametrize('accept', ['*/*', 'application/json', None])
def test_an_unweighted_star_or_no_accept_selects_json(client, accept):
    headers = {'Accept': accept} if accept else {}

    res = client.get(CATEGORIES_URL, headers=headers)

    assert res.headers['content-type'] == 'application/json'


def test_text_html_selects_the_browsable_page(client):
    res = client.get(CATEGORIES_URL, headers={'Accept': 'text/html'})

    assert res.status_code == 200
    assert res.headers['content-type'] == 'text/html; charset=utf-8'
    assert res.headers['vary'] == 'Accept, Accept-Language, Cookie'
    assert res.cookies['csrftoken']


def test_the_format_parameter_serves_the_browsable_page(client):
    res = client.get(f'{CATEGORIES_URL}?format=api')

    assert res.headers['content-type'] == 'text/html; charset=utf-8'
    assert res.cookies['csrftoken']


def test_the_suffix_outranks_the_format_and_the_accept_header(client):
    res = client.get(f'{CATEGORIES_URL[:-1]}.json?format=api',
                     headers={'Accept': 'text/html'})

    assert res.headers['content-type'] == 'application/json'

    res = client.get(f'{CATEGORIES_URL}?format=json',
                     headers={'Accept': 'text/html'})

    assert res.headers['content-type'] == 'application/json'


def test_an_empty_format_is_ignored_and_the_last_repeat_wins(client):
    res = client.get(f'{CATEGORIES_URL}?format=', headers={
        'Accept': 'text/html'})

    assert res.headers['content-type'] == 'text/html; charset=utf-8'

    res = client.get(f'{CATEGORIES_URL}?format=api&format=json')

    assert res.headers['content-type'] == 'application/json'


def test_the_format_is_case_sensitive(client):
    res = client.get(f'{CATEGORIES_URL}?format=JSON')

    assert res.status_code == 404
    assert res.json() == {'detail': 'Bulunamadı.'}


def test_an_unknown_format_is_refused_before_the_caller_is_known(client):
    res = client.get('/api/recipe/messages/?format=xml')

    assert res.status_code == 404
    assert res.json() == {'detail': 'Bulunamadı.'}


def test_a_refused_renderer_is_not_acceptable(client):
    res = client.get(CATEGORIES_URL, headers={'Accept': 'application/xml'})

    assert res.status_code == 406
    assert res.json() == {
        'detail': 'İsteğe ait Accept başlık bilgisi yanıt verilecek başlık '
                  'bilgileri arasında değil.',
    }


@pytest.mark.parametrize('path', [
    '/api/recipe/categories.json',
    '/api/recipe/categories.json/',
    '/api/recipe/categories/5.json',
    '/api/recipe/categories/5.json/',
    '/api/user/admin/users.json',
])
def test_a_suffix_resolves_with_and_without_a_slash(client, path):
    assert client.get(path).status_code in (200, 403)


@pytest.mark.parametrize('path', [
    '/api/recipe/categories/5.JSON',
    '/api/recipe/categories/5.',
    '/api/recipe/categories/.json',
    '/api/recipe/categories/5.json.json',
])
def test_a_suffix_that_does_not_split_misses_the_route(client, path):
    res = client.get(path)

    assert res.status_code == 404
    assert res.headers['content-type'] == 'text/html; charset=utf-8'


def test_the_user_routes_carry_no_suffixes(client):
    res = client.get('/api/user/me.json')

    assert res.status_code == 404
    assert res.headers['content-type'] == 'text/html; charset=utf-8'
