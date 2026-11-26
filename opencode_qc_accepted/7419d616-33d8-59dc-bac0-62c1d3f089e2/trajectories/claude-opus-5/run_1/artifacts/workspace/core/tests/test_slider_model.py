"""The sliders."""

from conftest import make_slider

from core.models import slider_image_file_path


def test_a_slider_keeps_its_flags(session):
    slider = make_slider(session, 'Bir afiş', is_active=False)

    assert slider.is_active is False
    assert slider.is_approval is False
    assert slider.is_delete is False
    assert slider.image_url is None
    assert str(slider) == 'Bir afiş'


def test_the_image_path_carries_a_doubled_slash(session):
    assert slider_image_file_path(None, 'afis.webp') == \
        'static/img//afis.webp'
