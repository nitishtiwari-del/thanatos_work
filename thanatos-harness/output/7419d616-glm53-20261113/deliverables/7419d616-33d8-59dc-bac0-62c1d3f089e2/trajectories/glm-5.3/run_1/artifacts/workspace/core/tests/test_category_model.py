"""The category model, the way the recipe routes rely on it."""

import pytest

from core import models
from core.models import User


def make_user(database, email='test@hotmail.com', password='123qwe'):
    return User.objects.create_user(
        database, email=email, password=password, username=email.split('@')[0])


class TestCategoryModel:

    def test_category_str(self, database):
        category = models.Category(
            user_id=make_user(database).pk,
            name='Python programlama',
            title='Python programlama',
            short_name='python',
        ).save(database)

        assert str(category) == category.name

    def test_category_name_unique_check(self, database):
        models.Category(
            user_id=make_user(database).pk,
            name='PythonTest',
            title='PythonTest',
            short_name='python',
        ).save(database)

        with pytest.raises(Exception):
            models.Category(
                user_id=make_user(database,
                                  email='test2@hotmail.com').pk,
                name='PythonTest',
                title='PythonTest',
                short_name='python2',
            ).save(database)

    def test_category_short_name_unique_check(self, database):
        models.Category(
            user_id=make_user(database).pk,
            name='Python2',
            title='Python2',
            short_name='python',
        ).save(database)

        with pytest.raises(Exception):
            models.Category(
                user_id=make_user(database,
                                  email='test2@hotmail.com').pk,
                name='Python',
                title='Python',
                short_name='python',
            ).save(database)

    def test_category_title_h1_defaults_to_title(self, database):
        category = models.Category(
            user_id=make_user(database).pk,
            name='Python3',
            title='Python Öğren',
            short_name='python3',
        ).save(database)

        assert category.title_h1 == category.title

    def test_category_slug_search_includes_the_row(self, database):
        """A slug search includes the row itself, so it moves forward."""
        category = models.Category(
            user_id=make_user(database).pk,
            name='Python4',
            title='Python4',
            short_name='python4',
        ).save(database)

        category.save(database)

        assert category.slug == 'python4-1'
