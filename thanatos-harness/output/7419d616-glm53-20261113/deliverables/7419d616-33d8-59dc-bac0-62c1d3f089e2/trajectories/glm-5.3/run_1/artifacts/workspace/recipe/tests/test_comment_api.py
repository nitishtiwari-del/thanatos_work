"""The comment routes, driven the way a client drives them."""

import pytest

from core.models import Article, Comment

COMMENT_URL = '/api/recipe/comments/'

ARTICLE_TYPE = 10
COMMENT_TYPE = 11


class TestPublicCommentApi:
    """The comment routes, reached without credentials."""

    def test_comment_list(self, client):
        response = client.get(COMMENT_URL)

        assert response.status_code == 200

    def test_comment_create(self, client, database):
        article = Article(
            title='Pythont.Com on BBC',
            title_h1='Do you hear us? Pythontr...',
            description='bla bla....',
            content='bla bla....bla......',
            is_active=True,
        ).save(database)
        database.commit()

        content = {
            'content_type': ARTICLE_TYPE,
            'object_id': article.pk,
            'email': 'tttes@gmail.com',
            'name': 'Ttte',
            'ip': '127.0.0.1',
            'is_active': True,
        }
        response = client.post(COMMENT_URL, json=content)
        assert response.status_code == 201

        response = client.get(COMMENT_URL)
        assert response.status_code == 200


class TestPrivateCommentApi:
    """The comment routes, reached with credentials."""

    @pytest.fixture
    def author(self, log_in):
        _response, account, key = log_in(email='test12@hotmail.com',
                                         password='123qwe')
        return account, key

    @pytest.fixture
    def article(self, database, author):
        _account, _key = author
        row = Article(
            title='Pythont.Com on BBC',
            title_h1='Do you hear us? Pythontr...',
            description='bla bla....',
            content='bla bla....bla......',
            is_active=True,
        ).save(database)
        database.commit()
        return row

    @pytest.fixture
    def speak(self, client, author):
        _account, key = author

        def speak(method, url, **payload):
            return client.request(method, url, json=payload or None, headers={
                'Authorization': 'Token %s' % key,
            })
        return speak

    def test_create_comment(self, client, article, author):
        account, key = author
        content = {
            'content': 'Deneme',
            'email': 'test12@hotmail.com',
            'name': 'TEST',
            'ip': '127.0.0.1',
            'user': account.pk,
            'content_type': ARTICLE_TYPE,
            'object_id': article.pk,
            'comments': [],
        }
        response = client.post(COMMENT_URL, json=content, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 201

    def test_update_article_comment(self, database, speak, author, article):
        account, _key = author
        comment = Comment(
            content='Test Comment',
            email='test12@hotmail.com',
            name='TEST',
            ip='127.0.0.1',
            content_type_id=ARTICLE_TYPE,
            object_id=article.pk,
            is_active=True,
            user_id=account.pk,
        ).save(database)
        database.commit()

        content = {
            'content': '............... bla bla ...  bla ........',
        }

        response = speak('PATCH',
                         COMMENT_URL + '%d/?comment_type=article' % comment.pk,
                         **content)

        assert response.status_code == 200
        assert response.json()['content'] == content['content']

    def test_update_comment_comment(self, database, speak, author, article):
        account, _key = author
        parent = Comment(
            content='Test Comment Parent',
            email='test12@hotmail.com',
            name='TEST Parent',
            ip='127.0.0.1',
            content_type_id=ARTICLE_TYPE,
            object_id=article.pk,
            is_active=True,
            user_id=account.pk,
        ).save(database)
        child = Comment(
            content='Test Comment Child',
            email='test12@hotmail.com',
            name='TEST Child',
            ip='127.0.0.1',
            content_type_id=COMMENT_TYPE,
            object_id=parent.pk,
            is_active=True,
            user_id=account.pk,
        ).save(database)
        database.commit()

        content = {
            'content': '............... bla bla ...  bla ........',
        }

        response = speak('PATCH',
                         COMMENT_URL + '%d/?comment_type=comment' % child.pk,
                         **content)

        assert response.status_code == 200
        assert response.json()['content'] == content['content']

    def test_update_another_callers_comment(
            self, database, client, log_in, author, article):
        """Only the author may rewrite a comment."""
        account, key = author
        _response, _other, other_key = log_in(
            email='other@hotmail.com', password='123qwe')
        comment = Comment(
            content='Another callers comment',
            email='test12@hotmail.com',
            name='TEST',
            ip='127.0.0.1',
            content_type_id=ARTICLE_TYPE,
            object_id=article.pk,
            is_active=True,
            user_id=account.pk,
        ).save(database)
        database.commit()

        response = client.patch(COMMENT_URL + '%d/' % comment.pk,
                                json={'content': 'x'},
                                headers={
                                    'Authorization': 'Token %s' % other_key,
                                })

        assert response.status_code == 403
        assert response.json() == {'detail': 'You must be the owner '
                                             'of this object.'}

    def test_update_a_reply_without_the_type_named(
            self, database, speak, author, article):
        """The detail route sees article comments only, so a reply misses."""
        account, _key = author
        parent = Comment(
            content='Test Comment Parent',
            email='test12@hotmail.com',
            name='TEST Parent',
            ip='127.0.0.1',
            content_type_id=ARTICLE_TYPE,
            object_id=article.pk,
            is_active=True,
            user_id=account.pk,
        ).save(database)
        child = Comment(
            content='Test Comment Child',
            email='test12@hotmail.com',
            name='TEST Child',
            ip='127.0.0.1',
            content_type_id=COMMENT_TYPE,
            object_id=parent.pk,
            is_active=True,
            user_id=account.pk,
        ).save(database)
        database.commit()

        response = speak('PATCH', COMMENT_URL + '%d/' % child.pk,
                         content='............... bla bla ...  bla ........')

        assert response.status_code == 404
        assert response.json() == {'detail': 'No Comment matches '
                                             'the given query.'}

    def test_update_a_comment_without_an_author(
            self, database, speak, article):
        """A comment with no author can never be owned, so the check raises."""
        comment = Comment(
            content='An anonymous comment',
            email='test12@hotmail.com',
            name='TEST',
            ip='127.0.0.1',
            content_type_id=ARTICLE_TYPE,
            object_id=article.pk,
            is_active=True,
        ).save(database)
        database.commit()

        response = speak('PATCH', COMMENT_URL + '%d/' % comment.pk,
                         content='............... bla bla ...  bla ........')

        assert response.status_code == 500
