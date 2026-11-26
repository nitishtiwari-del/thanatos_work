"""The tests of the API of the articles."""
from sqlalchemy.orm.exc import NoResultFound

from app.api.test import APIClient, TestCase
from core.models import Category, Article, get_user_model
from core.urls import reverse

ARTICLES_URL = reverse('recipe:article-list')
ARTICLES_URL_ME = '{}{}'.format(ARTICLES_URL, '?me=true')


def detail_url(id=1):
    return reverse('recipe:article-detail', args=[id])


class PublicArticleApiTest(TestCase):
    """The articles of the site, for anyone."""

    def setUp(self):
        self.user = get_user_model().objects.create_user(
            'test1@hotmail.com',
            '123qwe',
        )
        self.client = APIClient()

    def test_list_not_login_requried(self):
        res = self.client.get(ARTICLES_URL)
        self.assertEqual(res.status_code, 404)

    def test_404_article_login_not_required(self):
        url = detail_url(1)
        with self.assertRaises(NoResultFound):
            self.client.get(url)

    def test_dont_create_article(self):
        category = Category.objects.create(
            user=self.user, name="veritabani mysql", short_name='mysql',
            title='Mysql',
        )
        content = {
            'categories': [category.id],
            'title': 'How to update for dictionary',
            'title_h1': 'Upade for dictionary on Python Programming Language',
            'description': 'Bla bla bla',
            'content': '............... bla bla ...  bla ........',
            'user': [self.user.id],
        }
        res = self.client.post(ARTICLES_URL, content)
        self.assertEqual(res.status_code, 401)

    def test_get_article(self):
        category = Category.objects.create(
            user=self.user, name="veritabani mysql", short_name='mysql',
            title='Mysql',
        )
        article = Article.objects.create(
            title='How to update for dictionary',
            title_h1='Upade for dictionary on Python Programming Language',
            description='Bla bla bla',
            content='............... bla bla ...  bla ........',
            is_active=True,
        )
        article.categories.add(category)
        url = detail_url(article.id)

        res = self.client.get(url)
        self.assertEqual(res.status_code, 200)


class PrivateArticleApiTest(TestCase):
    """The articles of the site, for a user of the site."""

    def setUp(self):
        self.user = get_user_model().objects.create_user(
            'test12@hotmail.com',
            '123qwe',
        )
        self.client = APIClient()
        self.client.force_authenticate(self.user)

    def test_create_article(self):
        category = Category.objects.create(
            user=self.user, name="veritabani mysql", short_name='mysql',
            title='Mysql',
        )
        content = {
            'categories': [category.id],
            'title': 'Deneme',
            'title_h1': 'Upade for dictionary on Python Programming Language',
            'description': 'Bla bla bla',
            'content': '............... bla bla ...  bla ........',
            'user': [self.user.id],
        }

        res = self.client.post(ARTICLES_URL, content)
        self.assertEqual(res.status_code, 201)

    def test_update_article(self):
        category = Category.objects.create(
            user=self.user, name="veritabani mysql", short_name='mysql',
            title='Mysql',
        )
        article = Article.objects.create(
            title='How to update for dictionary',
            title_h1='Upade for dictionary on Python Programming Language',
            description='Bla bla bla',
            content='............... bla bla ...  bla ........',
            is_active=True,
            user=self.user,
        )
        content = {
            'id': article.id,
            'categories': [category.id],
            'title': 'Deneme',
            'title_h1': 'Upade for dictionary on Python Programming Language',
            'description': 'Bla bla bla',
            'content': '............... bla bla ...  bla ........',
            'user': [self.user.id],
        }
        url = detail_url(article.id)

        res = self.client.put(url, content)
        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.data['title'], content['title'])

    def test_dont_delete_article(self):
        category = Category.objects.create(
            user=self.user, name="veritabani mysql", short_name='mysql',
            title='Mysql',
        )
        article = Article.objects.create(
            title='How to update for dictionary',
            title_h1='Upade for dictionary on Python Programming Language',
            description='Bla bla bla',
            content='............... bla bla ...  bla ........',
            is_active=True,
            user=self.user,
        )
        article.categories.add(category)
        url = detail_url(article.id)

        res = self.client.delete(url)
        self.assertEqual(res.status_code, 204)

    def test_filter_me_get(self):
        different_user = get_user_model().objects.create_user(
            'differentuser@hotmail.com',
            '123qwe',
        )

        category = Category.objects.create(
            user=self.user, name="veritabani mysql", short_name='mysql',
            title='Mysql',
        )

        article = Article.objects.create(
            title='How to update for dictionary',
            title_h1='Upade for dictionary on Python Programming Language',
            description='Bla bla bla',
            content='............... bla bla ...  bla ........',
            is_active=True,
            user=self.user,
        )
        article.categories.add(category)

        article = Article.objects.create(
            title='Python for and wihle syntax',
            title_h1='Bla bla',
            description='Bla bla bla',
            content='............... bla bla ...  bla ........',
            is_active=True,
            user=different_user,
        )
        article.categories.add(category)

        article = Article.objects.create(
            title='Mongoos and Nodejs',
            title_h1='Bla bla bla',
            description='Bla bla bla',
            content='............... bla bla ...  bla ........',
            is_active=True,
            user=self.user,
        )
        article.categories.add(category)
        res = self.client.get(ARTICLES_URL_ME)
        self.assertEqual(res.status_code, 200)
        self.assertEqual(len(res.data), 2)
