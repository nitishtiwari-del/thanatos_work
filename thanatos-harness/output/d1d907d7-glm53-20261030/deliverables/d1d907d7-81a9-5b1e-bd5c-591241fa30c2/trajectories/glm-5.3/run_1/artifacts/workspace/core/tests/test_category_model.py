"""The tests of the model of the categories."""
import sqlalchemy

from app.api.test import TestCase
from core.models import Category
from core.models import get_user_model


def make_user(email='test@hotmail.com', password='123qwe'):
    return get_user_model().objects.create_user(email, password)


def make_user_other(email='test2@hotmail.com', password='123qwe'):
    return get_user_model().objects.create_user(email, password)


class ModelTests(TestCase):
    """The categories of the articles."""

    def test_category_str(self):
        category = Category.objects.create(
            user=make_user(),
            name='Python programlama',
            title='Python Öğren',
            short_name='python',
        )

        self.assertEqual(str(category), category.name)

    def test_catgory_name_uniqe_check(self):
        Category.objects.create(
            user=make_user(),
            name='PythonTest',
            title='Python',
            short_name='python',
        )
        with self.assertRaises(sqlalchemy.exc.IntegrityError):
            Category.objects.create(
                user=make_user_other(),
                name='PythonTest',
                title='Another',
                short_name='python2',
            )

    def test_catgory_short_name_uniqe_check(self):
        Category.objects.create(
            user=make_user(),
            name='Python2',
            title='Python',
            short_name='python',
        )
        with self.assertRaises(sqlalchemy.exc.IntegrityError):
            Category.objects.create(
                user=make_user_other(),
                name='Another',
                title='Another',
                short_name='python',
            )
