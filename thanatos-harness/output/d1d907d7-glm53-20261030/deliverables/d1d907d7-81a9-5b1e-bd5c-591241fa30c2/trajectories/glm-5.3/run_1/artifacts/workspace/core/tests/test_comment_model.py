"""The tests of the model of the comments."""
from app.api.test import TestCase
from core.models import Article, Category, Comment, get_user_model


def make_user(email='test@hotmail.com', password='123qwe'):
    return get_user_model().objects.create_user(email, password)


def make_category(name='Php Programlama', title='Php', short_name='php'):
    return Category.objects.create(
        user=make_user(),
        name=name,
        title=title,
        short_name=short_name,
    )


class ModelTests(TestCase):
    """The comments of the articles and of the other comments."""

    def test_comment_str(self):
        user = make_user('test123@hotmail.com')
        article = Article.objects.create(
            user=user,
            title='Sqrt fonksiyonu  pythontr.com',
            description='bla bla....',
        )

        comment = Comment.objects.create(
            content_object=article,
            content='Bla bla',
            email='huseyin@pythontr.com',
            name='Pythontr',
            ip='127.0.0.1',
        )

        self.assertEqual(str(comment), comment.content)

    def test_reply_comment(self):
        user = make_user('test321@hotmail.com')
        article = Article.objects.create(
            user=user,
            title='Sqrt fonksiyonu  pythontr.com',
            description='bla bla....',
        )

        comment = Comment.objects.create(
            content_object=article,
            content='It is wonderful content',
            email='huseyin@pythontr.com',
            name='Pythontr',
            ip='127.0.0.1',
        )

        comment_reply = Comment.objects.create(
            content_object=comment,
            content='I am not thinking.....',
            email='huseyin@pythontr.com',
            name='Pythontr',
            ip='127.0.0.1',
        )

        self.assertGreaterEqual(comment_reply.content_object.id, 0)
        self.assertEqual(comment_reply.content_object.id, comment.id)
