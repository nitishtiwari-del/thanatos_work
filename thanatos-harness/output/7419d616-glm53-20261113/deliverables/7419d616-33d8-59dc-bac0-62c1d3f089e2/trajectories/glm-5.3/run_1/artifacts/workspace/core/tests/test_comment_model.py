"""The comment model, the way the recipe routes rely on it."""

from core.models import Article, Category, Comment, User

ARTICLE_TYPE = 10
COMMENT_TYPE = 11


def make_user(database, email='test@hotmail.com', password='123qwe'):
    return User.objects.create_user(
        database, email=email, password=password,
        username=email.split('@')[0])


def make_category(database, name='Php Programlama', short_name='php'):
    return Category(
        user_id=make_user(database).pk, name=name, title=name,
        short_name=short_name,
    ).save(database)


class TestCommentModel:

    def test_comment_str(self, database):
        category = make_category(database)
        user = make_user(database, email='test123@hotmail.com')
        article = Article(
            user_id=user.pk,
            title='Sqrt fonksiyonu  pythontr.com',
            title_h1='Sqrt fonksiyonu  pythontr.com',
            description='bla bla....',
        ).save(database)
        article.categories.append(category)

        comment = Comment(
            content_type_id=ARTICLE_TYPE,
            object_id=article.pk,
            content='Bla bla',
            email='huseyin@pythontr.com',
            name='Hüseyin',
            ip='127.0.0.1',
        ).save(database)

        assert str(comment) == comment.content

    def test_reply_comment(self, database):
        category = make_category(database)
        user = make_user(database, email='test321@hotmail.com')
        article = Article(
            user_id=user.pk,
            title='Sqrt fonksiyonu  pythontr.com',
            title_h1='Sqrt fonksiyonu  pythontr.com',
            description='bla bla....',
        ).save(database)
        article.categories.append(category)

        comment = Comment(
            content_type_id=ARTICLE_TYPE,
            object_id=article.pk,
            content='It is wonderful content',
            email='huseyin@pythontr.com',
            name='Hüseyin',
            ip='127.0.0.1',
        ).save(database)

        comment_reply = Comment(
            content_type_id=COMMENT_TYPE,
            object_id=comment.pk,
            content='I am not thinking.....',
            email='huseyin@pythontr.com',
            name='Hüseyin',
            ip='127.0.0.1',
        ).save(database)

        assert comment_reply.object_id >= 0
