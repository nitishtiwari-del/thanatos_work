"""The tests of the API of the comments."""
from app.api.test import APIClient, TestCase
from core.models import Article, Comment, ContentType, get_user_model

COMMENT_URL = '/api/recipe/comments/'


class PublicCommentApiTest(TestCase):
    """The comments of the site, for anyone."""

    def setUp(self):
        self.client = APIClient()

    def test_comment_list(self):
        res = self.client.get(COMMENT_URL)
        self.assertEqual(res.status_code, 200)

    def test_comment_create(self):
        article = Article.objects.create(
            title='Pythont.Com on BBC',
            title_h1='Do you hear us? Pythontr...',
            description='bla bla....',
            content='bla bla....bla......',
            is_active=True,
        )
        content_type = ContentType.objects.get_for_model(Article)
        content = {
            'content_type': content_type.id,
            'object_id': article.id,
            'email': 'tttes@gmail.com',
            'name': 'Ttte',
            'ip': '127.0.0.1',
            'is_active': True,
        }
        res = self.client.post(COMMENT_URL, content)
        self.assertEqual(res.status_code, 201)
        res = self.client.get(COMMENT_URL)
        self.assertEqual(res.status_code, 200)


class PrivateCommentApiTest(TestCase):
    """The comments of the site, for a user of the site."""

    def setUp(self):
        self.user = get_user_model().objects.create_user(
            'test12@hotmail.com',
            '123qwe',
        )
        self.client = APIClient()
        self.client.force_authenticate(self.user)

    def test_create_comment(self):
        article = Article.objects.create(
            title='Pythont.Com on BBC',
            title_h1='Do you hear us? Pythontr...',
            description='bla bla....',
            content='bla bla....bla......',
            is_active=True,
        )

        content = {
            "content": "Deneme",
            "email": "test12@hotmail.com",
            "name": "TEST",
            "ip": "127.0.0.1",
            "user": [self.user.id],
            "content_type": ContentType.objects.get_for_model(Article).id,
            "object_id": article.id,
            "comments": [],
        }
        res = self.client.post(COMMENT_URL, content)
        self.assertEqual(res.status_code, 201)

    def test_update_article_comment(self):
        article = Article.objects.create(
            title='Pythont.Com on BBC',
            title_h1='Do you hear us? Pythontr...',
            description='bla bla....',
            content='bla bla....bla......',
            is_active=True,
        )
        comment = Comment.objects.create(
            content='Test Comment',
            email='test12@hotmail.com',
            name='TEST',
            ip='127.0.0.1',
            content_type=ContentType.objects.get_for_model(Article),
            object_id=article.id,
            is_active=True,
            user=self.user,
        )
        content = {
            'content': '............... bla bla ...  bla ........',
        }

        url = '{}{}/?comment_type=article'.format(COMMENT_URL, comment.id)

        res = self.client.patch(url, content)
        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.data['content'], content['content'])

    def test_update_comment_comment(self):
        article = Article.objects.create(
            title='Pythont.Com on BBC',
            title_h1='Do you hear us? Pythontr...',
            description='bla bla....',
            content='bla bla....bla......',
            is_active=True,
        )
        parent_comment = Comment.objects.create(
            content='Test Comment Parent',
            email='test12@hotmail.com',
            name='TEST Parent',
            ip='127.0.0.1',
            content_type=ContentType.objects.get_for_model(Article),
            object_id=article.id,
            is_active=True,
            user=self.user,
        )

        child_comment = Comment.objects.create(
            content='Test Comment Child',
            email='test12@hotmail.com',
            name='TEST Child',
            ip='127.0.0.1',
            content_type=ContentType.objects.get_for_model(Comment),
            object_id=parent_comment.id,
            is_active=True,
            user=self.user,
        )
        content = {
            'content': '............... bla bla ...  bla ........',
        }

        url = '{}{}/?comment_type=comment'.format(COMMENT_URL, child_comment.id)

        res = self.client.patch(url, content)
        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.data['content'], content['content'])
