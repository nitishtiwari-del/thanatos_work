"""The article routes, driven the way a client drives them."""

import pytest

from core.models import Article, Category

ARTICLES_URL = '/api/recipe/articles/'
ARTICLES_URL_ME = ARTICLES_URL + '?me=true'


def detail_url(pk):
    """The detail address of one article."""
    return ARTICLES_URL + '%s/' % pk


class TestPublicArticleApi:
    """The article routes, reached without credentials."""

    @pytest.fixture
    def author(self, log_in):
        _response, account, key = log_in(email='test1@hotmail.com',
                                         password='123qwe')
        return account, key

    def test_list_not_login_required(self, client):
        response = client.get(ARTICLES_URL)

        assert response.status_code == 404

    def test_404_article_login_not_required(self, client):
        response = client.get(detail_url(1))

        assert response.status_code == 500

    def test_dont_create_article(self, client, database, author):
        account, _key = author
        category = Category(name='veritabani mysql',
                            title='veritabani mysql',
                            short_name='mysql').save(database)
        database.commit()

        response = client.post(ARTICLES_URL, json={
            'categories': [category.pk],
            'title': 'How to update for dictionary',
            'title_h1': 'Upade for dictionary on Python Programming Language',
            'description': 'Bla bla bla',
            'content': '............... bla bla ...  bla ........',
            'user': [account.pk],
        })

        assert response.status_code == 401

    def test_get_article(self, client, database, author):
        _account, _key = author
        category = Category(name='veritabani mysql',
                            title='veritabani mysql',
                            short_name='mysql').save(database)
        article = Article(
            title='How to update for dictionary',
            title_h1='Upade for dictionary on Python Programming Language',
            description='Bla bla bla',
            content='............... bla bla ...  bla ........',
            is_active=True,
        ).save(database)
        article.categories = [category]
        database.commit()

        response = client.get(detail_url(article.pk))

        assert response.status_code == 200


class TestPrivateArticleApi:
    """The article routes, reached with credentials."""

    @pytest.fixture
    def author(self, log_in):
        _response, account, key = log_in(email='test12@hotmail.com',
                                         password='123qwe')
        return account, key

    @pytest.fixture
    def speak(self, client, author):
        _account, key = author

        def speak(method, url, **payload):
            return client.request(method, url, json=payload or None, headers={
                'Authorization': 'Token %s' % key,
            })
        return speak

    def test_create_article(self, client, database, author):
        _account, key = author
        category = Category(name='veritabani mysql',
                            title='veritabani mysql',
                            short_name='mysql').save(database)
        database.commit()

        content = {
            'categories': [category.pk],
            'title': 'Deneme',
            'title_h1': 'Upade for dictionary on Python Programming Language',
            'description': 'Bla bla bla',
            'content': '............... bla bla ...  bla ........',
        }

        response = client.post(ARTICLES_URL, json=content, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 201

    def test_update_article(self, client, database, author):
        account, key = author
        category = Category(name='veritabani mysql',
                            title='veritabani mysql',
                            short_name='mysql').save(database)
        article = Article(
            title='How to update for dictionary',
            title_h1='Upade for dictionary on Python Programming Language',
            description='Bla bla bla',
            content='............... bla bla ...  bla ........',
            is_active=True,
            user_id=account.pk,
        ).save(database)
        database.commit()

        content = {
            'id': article.pk,
            'categories': [category.pk],
            'title': 'Deneme',
            'title_h1': 'Upade for dictionary on Python Programming Language',
            'description': 'Bla bla bla',
            'content': '............... bla bla ...  bla ........',
            'user': account.pk,
        }

        response = client.put(detail_url(article.pk), json=content, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200
        assert response.json()['title'] == content['title']

    def test_dont_delete_article(self, client, database, author):
        account, key = author
        category = Category(name='veritabani mysql',
                            title='veritabani mysql',
                            short_name='mysql').save(database)
        article = Article(
            title='How to update for dictionary',
            title_h1='Upade for dictionary on Python Programming Language',
            description='Bla bla bla',
            content='............... bla bla ...  bla ........',
            is_active=True,
            user_id=account.pk,
        ).save(database)
        article.categories = [category]
        database.commit()

        response = client.delete(detail_url(article.pk), headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 204

    def test_filter_me_get(self, client, database, log_in):
        _response, account, key = log_in(email='test12@hotmail.com',
                                         password='123qwe')
        _response, different, _key = log_in(
            email='differentuser@hotmail.com', password='123qwe')
        category = Category(name='veritabani mysql',
                            title='veritabani mysql',
                            short_name='mysql').save(database)
        database.commit()

        for title, owner in (('How to update for dictionary', account),
                             ('Python for and wihle syntax', different),
                             ('Mongoos and Nodejs', account)):
            article = Article(
                title=title, title_h1='Bla bla', description='Bla bla bla',
                content='............... bla bla ...  bla ........',
                is_active=True, user_id=owner.pk,
            ).save(database)
            article.categories = [category]
        database.commit()

        response = client.get(ARTICLES_URL_ME, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200
        assert len(response.json()['results']) == 2

    def test_create_without_description_and_content(
            self, client, database, author):
        """The two text fields are blank in the model, so they are optional."""
        _account, key = author
        category = Category(name='veritabani mysql',
                            title='veritabani mysql',
                            short_name='mysql').save(database)
        database.commit()

        response = client.post(ARTICLES_URL, json={
            'categories': [category.pk],
            'title': 'A bare article',
            'title_h1': 'A bare article',
        }, headers={'Authorization': 'Token %s' % key})

        assert response.status_code == 201
        assert response.json()['description'] == ''
        assert response.json()['content'] == ''

    def test_is_delete_is_writable(self, client, database, author):
        """The article's delete flag is a writable field, unlike a slider's."""
        account, key = author
        article = Article(
            title='The deleted one', title_h1='The deleted one',
            description='', content='', is_active=True,
            user_id=account.pk,
        ).save(database)
        database.commit()

        response = client.patch(detail_url(article.pk), json={
            'is_delete': True,
        }, headers={'Authorization': 'Token %s' % key})
        database.expire_all()

        assert response.status_code == 200
        assert response.json()['is_delete'] is True
        assert article.is_delete is True

    def test_a_category_that_is_not_there_is_a_type_error(
            self, client, database, author):
        """A primary key that is not one names the type that arrived."""
        _account, key = author

        response = client.post(ARTICLES_URL, json={
            'categories': ['not a key'],
            'title': 'The typed article',
            'title_h1': 'The typed article',
        }, headers={'Authorization': 'Token %s' % key})

        assert response.status_code == 400
        assert response.json() == {'categories': [
            'Hatalı tip. Pk değeri beklenirken, alınan str.']}

    def test_a_key_that_is_not_there_raises(self, client, author):
        """An article the collection does not name raises, not 404."""
        _account, key = author

        response = client.get(detail_url(99999), headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 500
