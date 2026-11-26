"""The article model, the way the recipe routes rely on it."""

import pytest

from core.models import Article, Category, User


def make_user(database, email='testarticle@hotmail.com', password='123qwe'):
    return User.objects.create_user(
        database, email=email, password=password,
        username=email.split('@')[0])


def make_category(database, name='Python Article Programlama',
                  short_name='python article'):
    return Category(
        user_id=make_user(database).pk, name=name, title=name,
        short_name=short_name,
    ).save(database)


class TestArticleModel:

    def test_article_str(self, database):
        category = make_category(database)
        user = make_user(database, email='testarticleother@hotmail.com')
        article = Article(
            user_id=user.pk,
            title='Python programlama',
            title_h1='Python programlama',
            description='python',
            approval_user_id=user.pk,
        ).save(database)
        article.categories.append(category)

        assert str(article) == article.title

    def test_article_title_unique_check(self, database):
        Article(
            user_id=make_user(database).pk,
            title='Python',
            title_h1='Python',
            description='python',
            approval_user_id=make_user(
                database, email='testarticleother@hotmail.com').pk,
        ).save(database)

        with pytest.raises(Exception):
            Article(
                user_id=make_user(database).pk,
                title='Python',
                title_h1='Python',
                description='python2',
                approval_user_id=make_user(database,
                                           email='other2@hotmail.com').pk,
            ).save(database)

    def test_article_read_only_categories(self, database):
        """The categories of an article are the join table's rows."""
        category = make_category(database)
        user = make_user(database, email='reader@hotmail.com')
        article = Article(
            user_id=user.pk,
            title='Python read count',
            title_h1='Python read count',
            description='python',
        ).save(database)
        article.categories.append(category)

        assert [row.pk for row in article.categories] == [category.pk]
