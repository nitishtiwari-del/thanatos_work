"""The tests of the model of the articles."""
import sqlalchemy

from app.api.test import TestCase
from core.models import Article, Category, get_user_model


def make_user(email='testarticle@hotmail.com', password='123qwe'):
    return get_user_model().objects.create_user(email, password)


def make_user_other(email='testarticleother@hotmail.com', password='123qwe'):
    return get_user_model().objects.create_user(email, password)


def make_category(name='Python Article Programlama',
                  title='Python Öğren',
                  short_name='python article'):
    return Category.objects.create(
        user=make_user(),
        name=name,
        title=title,
        short_name=short_name,
    )


class ModelTests(TestCase):
    """The articles of the site."""

    def test_article_str(self):
        category = make_category()
        user = make_user_other()

        article = Article.objects.create(
            user=user,
            title='Python programlama',
            description='python',
            approval_user=user,
        )
        article.categories.add(category)

        self.assertEqual(str(article), article.title)

    def test_article_title_uniqe_check(self):
        from core.models import Article

        Article.objects.create(
            user=make_user(),
            title='Python',
            description='python',
            approval_user=make_user_other(),
        )
        with self.assertRaises(sqlalchemy.exc.IntegrityError):
            Article.objects.create(
                user=make_user(),
                title='Python',
                description='python2',
                approval_user=make_user_other(),
            )

    def test_article_category_type_error(self):
        from core.models import Article

        with self.assertRaises(TypeError):
            Article.objects.create(
                user=make_user_other(),
                category=None,
                title='Python',
                description='python',
                approval_user=make_user(),
            )
