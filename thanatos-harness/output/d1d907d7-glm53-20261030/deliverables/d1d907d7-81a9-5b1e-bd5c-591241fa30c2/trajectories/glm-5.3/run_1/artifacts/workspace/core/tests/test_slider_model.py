"""The tests of the model of the sliders."""
import sqlalchemy

from app.api.test import TestCase
from core.models import Slider, get_user_model


def make_user(email='testarticle@hotmail.com', password='123qwe'):
    return get_user_model().objects.create_user(email, password)


def make_user_other(email='testarticleother@hotmail.com', password='123qwe'):
    return get_user_model().objects.create_user(email, password)


class ModelTests(TestCase):
    """The sliders of the front page."""

    def test_slider_str(self):
        user = make_user_other()
        slider = Slider.objects.create(
            user=user,
            title='Python programlama',
            description='python',
            link='https://www.pythontr.com',
            approval_user=user,
        )

        self.assertEqual(str(slider), slider.title)

    def test_slider_title_uniqe_check(self):
        Slider.objects.create(
            user=make_user(),
            title='Python programlama',
            description='python',
            link='https://www.pythontr.com',
            approval_user=make_user_other(),
        )
        with self.assertRaises(sqlalchemy.exc.IntegrityError):
            Slider.objects.create(
                user=make_user(),
                title='Python programlama',
                description='python',
                link='https://www.pythontr.com',
                approval_user=make_user_other(),
            )
