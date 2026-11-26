"""The comments of the recipe API."""

from conftest import authorize, make_article, make_comment

from core.models import Article, Comment

COMMENTS_URL = '/api/recipe/comments/'


def detail_url(key):
    return f'{COMMENTS_URL}{key}/'


def test_the_collection_is_open_and_shows_article_comments(client, session):
    article = make_article(session, 'Bir yazı', is_active=True)
    make_comment(session, Article, article, name='Ali')
    make_comment(session, Article, article, name='Veli', is_active=False)

    res = client.get(COMMENTS_URL)

    assert res.status_code == 200
    results = res.json()['results']
    assert [row['name'] for row in results] == ['Ali']
    assert list(results[0]) == ['id', 'content', 'email', 'name', 'ip',
                                'user', 'content_type', 'object_id',
                                'comments']
    assert results[0]['content_type'] == 10


def test_a_comment_carries_its_replies(client, session):
    article = make_article(session, 'Bir yazı', is_active=True)
    comment = make_comment(session, Article, article, name='Ali')
    make_comment(session, Comment, comment, name='Veli')

    results = client.get(COMMENTS_URL).json()['results']

    assert len(results) == 1
    assert [reply['name'] for reply in results[0]['comments']] == ['Veli']
    assert results[0]['comments'][0]['content_type'] == 11


def test_the_reply_collection_is_narrowed_by_parent(client, session):
    article = make_article(session, 'Bir yazı', is_active=True)
    first = make_comment(session, Article, article, name='Ali')
    second = make_comment(session, Article, article, name='Veli')
    make_comment(session, Comment, first, name='Birinci')
    make_comment(session, Comment, second, name='İkinci')

    results = client.get(
        f'{COMMENTS_URL}?comment_type=comment&parent_id={first.id}'
    ).json()['results']

    assert [row['name'] for row in results] == ['Birinci']


def test_the_search_narrows_on_the_name(client, session):
    article = make_article(session, 'Bir yazı', is_active=True)
    make_comment(session, Article, article, name='Ali')
    make_comment(session, Article, article, name='Veli')

    results = client.get(f'{COMMENTS_URL}?search=ve').json()['results']

    assert [row['name'] for row in results] == ['Veli']


def test_anybody_may_write_a_comment(client, session):
    article = make_article(session, 'Bir yazı', is_active=True)

    res = client.post(COMMENTS_URL, json={
        'content': 'Merhaba', 'email': 'reader@pythontr.com',
        'name': 'Reader', 'ip': '127.0.0.1', 'content_type': 10,
        'object_id': article.id,
    })

    assert res.status_code == 201
    assert res.json()['user'] is None


def test_a_signed_in_author_is_recorded(client, session, user):
    article = make_article(session, 'Bir yazı', is_active=True)
    authorize(client, session, user)

    res = client.post(COMMENTS_URL, json={
        'content': 'Merhaba', 'email': 'reader@pythontr.com',
        'name': 'Reader', 'ip': '127.0.0.1', 'content_type': 10,
        'object_id': article.id,
    })

    assert res.json()['user'] == user.id


def test_reading_one_comment_needs_an_identity(client, session, user):
    article = make_article(session, 'Bir yazı', is_active=True)
    comment = make_comment(session, Article, article)

    assert client.get(detail_url(comment.id)).status_code == 401

    authorize(client, session, user)
    assert client.get(detail_url(comment.id)).status_code == 200


def test_a_reply_is_not_found_on_the_detail_route(client, session, user):
    article = make_article(session, 'Bir yazı', is_active=True)
    comment = make_comment(session, Article, article)
    reply = make_comment(session, Comment, comment)
    authorize(client, session, user)

    res = client.get(detail_url(reply.id))

    assert res.status_code == 404
    assert res.json() == {
        'detail': 'No Comment matches the given query.',
    }


def test_only_the_author_may_rewrite_a_comment(client, session, user,
                                               other_user):
    article = make_article(session, 'Bir yazı', is_active=True)
    mine = make_comment(session, Article, article, user_id=user.id)
    nobodys = make_comment(session, Article, article)
    authorize(client, session, user)

    assert client.patch(detail_url(mine.id),
                        json={'content': 'Yeni'}).status_code == 200
    assert client.patch(detail_url(nobodys.id),
                        json={'content': 'Yeni'}).status_code == 403

    authorize(client, session, other_user)
    res = client.patch(detail_url(mine.id), json={'content': 'Yeni'})

    assert res.status_code == 403
    assert res.json() == {'detail': 'You must be the owner of this object.'}
