"""The wire: the bytes, the headers and the page envelope of a response."""

import pytest

from conftest import authorize, make_article

from app import settings
from core.models import Category
from core.pagination import paginate

CATEGORIES_URL = '/api/recipe/categories/'
ARTICLES_URL = '/api/recipe/articles/'


def fill_pages(session, count=11):
    """Record enough categories for the collection to need more pages."""
    for number in range(count):
        name = f'Konu {number}'
        Category(name=name, title=name, title_h1=name,
                 short_name=name).save(session)


def test_a_json_body_is_compact_and_keeps_its_own_alphabet(client):
    res = client.get(f'{CATEGORIES_URL}5/')

    assert res.headers['content-type'] == 'application/json'
    assert res.content.startswith(b'{"id":5,')
    assert 'Hakkında' in res.text
    assert not res.content.endswith(b'\n')
    assert b', ' not in res.content.split(b'"content"')[0]


def test_a_scalar_detail_is_named_and_a_mapping_stands_alone(client):
    assert client.get(ARTICLES_URL).json() == {'detail': 'not_found'}
    assert client.post('/api/user/create/', json={}).json() == {
        'email': ['Bu alan zorunlu.'],
        'password': ['Bu alan zorunlu.'],
    }


def test_head_answers_the_status_of_get_without_a_body(client, session):
    make_article(session, 'Bir yazı', is_active=True)

    res = client.head(ARTICLES_URL)

    assert res.status_code == 200
    assert res.content == b''
    assert res.headers['allow'] == 'GET, POST, HEAD, OPTIONS'


def test_allow_is_stamped_on_every_routed_answer(client, session, user):
    article = make_article(session, 'Bir yazı', is_active=True)

    authorize(client, session, user)
    assert 'allow' in client.get(ARTICLES_URL).headers
    assert 'allow' in client.delete(f'{ARTICLES_URL}{article.id}/').headers
    assert 'allow' in client.get('/api/recipe/messages/4242/').headers
    assert 'allow' in client.post(ARTICLES_URL, json={}).headers


def test_allow_is_not_stamped_on_the_technical_page(client):
    res = client.get('/api/user/reset-password/confirm/')

    assert res.status_code == 500
    assert 'allow' not in res.headers


def test_the_page_envelope(client, session):
    fill_pages(session)

    document = client.get(CATEGORIES_URL).json()

    assert list(document) == ['count', 'first_page', 'last_page', 'next',
                              'previous', 'last_page_number',
                              'current_page', 'results']
    assert document['count'] == 28
    assert document['last_page_number'] == 2
    assert document['current_page'] == 1
    assert document['next'] == '/api/recipe/categories/?page=2'
    assert document['previous'] is None
    assert document['first_page'] is None
    assert document['last_page'] == '/api/recipe/categories/?page=2'
    assert len(document['results']) == 27


def test_the_last_page_and_the_links_back(client, session):
    fill_pages(session)

    document = client.get(f'{CATEGORIES_URL}?page=last').json()

    assert document['current_page'] == 2
    assert document['next'] is None
    assert document['last_page'] is None
    assert document['previous'] == '/api/recipe/categories/'
    assert document['first_page'] == '/api/recipe/categories/'
    assert len(document['results']) == 1


def test_an_empty_page_is_the_first_one(client):
    assert client.get(f'{CATEGORIES_URL}?page=').json()['current_page'] == 1


@pytest.mark.parametrize('page', ['nonsense', '0', '2'])
def test_a_page_that_is_not_there(client, page):
    res = client.get(f'{CATEGORIES_URL}?page={page}')

    assert res.status_code == 404
    assert res.json() == {'detail': 'Geçersiz sayfa.'}


def test_an_empty_result_set_still_reports_one_page(client, session,
                                                    staff_user):
    authorize(client, session, staff_user)

    document = client.get('/api/user/admin/page-visits/').json()

    assert document['count'] == 0
    assert document['last_page_number'] == 1


def test_the_link_back_to_the_first_page_drops_its_page(client, session):
    fill_pages(session)

    document = client.get(f'{CATEGORIES_URL}?page=2&search=').json()

    assert document['previous'] == '/api/recipe/categories/?search='
    assert document['first_page'] == document['previous']


def test_the_first_page_link_is_cut_by_a_regular_expression(client, session):
    # The expression takes the question mark with the page it removes.
    fill_pages(session, 60)

    document = client.get(f'{CATEGORIES_URL}?page=3&search=').json()

    assert document['previous'] == '/api/recipe/categories/?page=2&search='
    assert document['first_page'] == '/api/recipe/categories/&search='

    document = client.get(f'{CATEGORIES_URL}?search=&page=3').json()

    assert document['previous'] == '/api/recipe/categories/?search=&page=2'
    assert document['first_page'] == document['previous']


def test_without_a_page_size_the_collection_is_not_paginated():
    page_size = settings.API.pop('PAGE_SIZE')
    try:
        published = paginate(None, [1, 2, 3], list)
    finally:
        settings.API['PAGE_SIZE'] = page_size

    assert published == {'results': [1, 2, 3], 'unpaginated': True}


def test_the_page_size_of_the_collections_is_twenty_seven():
    assert settings.API['PAGE_SIZE'] == 27
    assert settings.API['DEFAULT_PAGINATION_CLASS'] == \
        'core.pagination.CustomPagination'
