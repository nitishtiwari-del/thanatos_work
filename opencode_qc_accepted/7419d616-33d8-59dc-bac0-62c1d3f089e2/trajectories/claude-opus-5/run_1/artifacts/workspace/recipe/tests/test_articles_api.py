"""The articles of the recipe API."""

import pytest

from conftest import authorize, make_article

from core.models import Article

ARTICLES_URL = '/api/recipe/articles/'


def detail_url(key):
    return f'{ARTICLES_URL}{key}/'


def test_an_empty_collection_is_not_found(client):
    res = client.get(ARTICLES_URL)

    assert res.status_code == 404
    assert res.json() == {'detail': 'not_found'}
    assert res.headers['allow'] == 'GET, POST, HEAD, OPTIONS'


def test_the_list_document(client, session, user):
    make_article(session, 'Bir yazı', is_active=True, user_id=user.id)

    document = client.get(ARTICLES_URL).json()['results'][0]

    assert list(document) == [
        'id', 'title', 'title_h1', 'description', 'image', 'read_count',
        'image_url', 'slug', 'categories', 'user', 'username', 'is_active',
        'is_approval', 'created_at', 'updated_at',
    ]
    assert document['username'] == 'user'
    assert document['user'] == user.id


def test_the_detail_document(client, session, user):
    article = make_article(session, 'Bir yazı', is_active=True,
                           user_id=user.id)

    document = client.get(detail_url(article.id)).json()

    assert list(document) == [
        'id', 'categories', 'title', 'title_h1', 'description', 'content',
        'image', 'read_count', 'image_url', 'slug', 'user', 'username',
        'is_active', 'is_approval', 'approval_user', 'is_delete', 'comments',
        'created_at', 'updated_at',
    ]


def test_the_collection_is_ordered_by_descending_key(client, session):
    make_article(session, 'Önce', is_active=True)
    make_article(session, 'Sonra', is_active=True)

    results = client.get(ARTICLES_URL).json()['results']

    assert [row['title'] for row in results] == ['Sonra', 'Önce']


def test_an_anonymous_list_sees_active_rows_only(client, session):
    make_article(session, 'Yayında', is_active=True)
    make_article(session, 'Taslak', is_active=False)

    results = client.get(ARTICLES_URL).json()['results']

    assert [row['title'] for row in results] == ['Yayında']


def test_the_category_filter_narrows_on_the_join_table(client, session):
    from core.models import Category

    python = session.get(Category, 5)
    article = make_article(session, 'Python yazısı', is_active=True)
    article.categories.append(python)
    session.commit()
    make_article(session, 'Başka yazı', is_active=True)

    results = client.get(f'{ARTICLES_URL}?category=5').json()['results']

    assert [row['title'] for row in results] == ['Python yazısı']
    assert results[0]['categories'] == [5]


def test_an_empty_owner_filter_raises_for_an_anonymous_caller(client,
                                                              session):
    make_article(session, 'Yayında', is_active=True)

    res = client.get(f'{ARTICLES_URL}?me=')

    assert res.status_code == 500


def test_the_owner_filter_drops_the_active_restriction(client, session,
                                                       user):
    authorize(client, session, user)
    make_article(session, 'Taslak', is_active=False, user_id=user.id)
    make_article(session, 'Başkası', is_active=True)

    results = client.get(f'{ARTICLES_URL}?me=1').json()['results']

    assert [row['title'] for row in results] == ['Taslak']


def test_an_empty_owner_filter_keeps_the_active_restriction(client, session,
                                                            user):
    authorize(client, session, user)
    make_article(session, 'Taslak', is_active=False, user_id=user.id)

    assert client.get(f'{ARTICLES_URL}?me=').status_code == 404


def test_an_article_is_addressed_by_key_or_slug(client, session):
    article = make_article(session, 'Bir yazı', is_active=True)

    assert client.get(detail_url(article.id)).status_code == 200
    assert client.get(detail_url(article.slug)).json()['id'] == article.id


def test_a_key_that_is_not_there_raises(client, session):
    assert client.get(detail_url(4242)).status_code == 500


def test_writing_needs_an_identity(client, session, user):
    payload = {'title': 'Yeni yazı', 'title_h1': 'Yeni yazı'}

    assert client.post(ARTICLES_URL, json=payload).status_code == 401

    authorize(client, session, user)
    res = client.post(ARTICLES_URL, json=payload)

    assert res.status_code == 201
    assert res.json()['user'] == user.id
    assert res.json()['is_active'] is False
    assert res.json()['slug'] == 'yeni-yazi'


def test_a_title_is_required(client, session, user):
    authorize(client, session, user)

    res = client.post(ARTICLES_URL, json={})

    assert res.status_code == 400
    assert res.json() == {
        'title': ['Bu alan zorunlu.'],
        'title_h1': ['Bu alan zorunlu.'],
    }


def test_only_staff_may_raise_the_approval_flag(client, session, user,
                                                staff_user):
    article = make_article(session, 'Bir yazı', is_active=True,
                           user_id=user.id)

    authorize(client, session, user)
    res = client.patch(detail_url(article.id), json={'is_approval': True})

    assert res.status_code == 400
    assert res.json() == {
        'is_approval': ['Onay durumunu sadece yöneticiler değiştirebilir.'],
    }

    authorize(client, session, staff_user)
    res = client.patch(detail_url(article.id), json={'is_approval': True})

    assert res.status_code == 200
    assert res.json()['approval_user'] == staff_user.id

    res = client.patch(detail_url(article.id), json={'is_approval': False})

    assert res.json()['approval_user'] is None


def test_ownership_is_not_enforced_on_a_detail_route(client, session, user,
                                                     other_user):
    article = make_article(session, 'Bir yazı', is_active=True,
                           user_id=user.id)
    authorize(client, session, other_user)

    assert client.patch(detail_url(article.id),
                        json={'title': 'Değişti'}).status_code == 200
    assert client.delete(detail_url(article.id)).status_code == 204


def test_a_deleted_article_stays_listed(client, session, user):
    article = make_article(session, 'Bir yazı', is_active=True,
                           user_id=user.id)
    authorize(client, session, user)

    res = client.delete(detail_url(article.id))

    assert res.status_code == 204
    assert res.content == b''
    assert 'content-type' not in res.headers
    session.expire_all()
    assert session.get(Article, article.id).is_delete is True
    assert client.get(ARTICLES_URL).json()['count'] == 1


def test_the_detail_route_advertises_delete(client, session):
    make_article(session, 'Bir yazı', is_active=True)

    res = client.get(detail_url(1))

    assert res.headers['allow'] == \
        'GET, PUT, PATCH, DELETE, HEAD, OPTIONS'


@pytest.mark.parametrize('method', ['put', 'patch'])
def test_an_anonymous_caller_is_asked_for_credentials(client, session,
                                                      method):
    make_article(session, 'Bir yazı', is_active=True)

    res = client.request(method, detail_url(1), json={})

    assert res.status_code == 401
    assert res.headers['www-authenticate'] == 'Token'
    assert res.json() == {'detail': 'Giriş bilgileri verilmedi.'}


def test_an_anonymous_caller_may_delete_an_article(client, session):
    # The rule of the destroy action owns no has_permission of its own, and
    # the detail route never checks the one it owns for an object.
    make_article(session, 'Bir yazı', is_active=True)

    assert client.delete(detail_url(1)).status_code == 204
