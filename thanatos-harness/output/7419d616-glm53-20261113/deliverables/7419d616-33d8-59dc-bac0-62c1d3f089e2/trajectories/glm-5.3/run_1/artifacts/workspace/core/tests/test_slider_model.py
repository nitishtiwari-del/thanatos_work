"""The slider model, the way the recipe routes rely on it."""

import pytest

from core.models import Slider, User


def make_user(database, email='testarticle@hotmail.com', password='123qwe'):
    return User.objects.create_user(
        database, email=email, password=password,
        username=email.split('@')[0])


class TestSliderModel:

    def test_slider_str(self, database):
        user = make_user(database, email='testarticleother@hotmail.com')
        slider = Slider(
            user_id=user.pk,
            title='Python programlama',
            description='python',
            link='https://www.pythontr.com',
            approval_user_id=user.pk,
        ).save(database)

        assert str(slider) == slider.title

    def test_slider_title_unique_check(self, database):
        Slider(
            user_id=make_user(database).pk,
            title='Python programlama',
            description='python',
            link='https://www.pythontr.com',
            approval_user_id=make_user(
                database, email='testarticleother@hotmail.com').pk,
        ).save(database)

        with pytest.raises(Exception):
            Slider(
                user_id=make_user(database).pk,
                title='Python programlama',
                description='python',
                link='https://www.pythontr.com',
                approval_user_id=make_user(database,
                                           email='other2@hotmail.com').pk,
            ).save(database)
