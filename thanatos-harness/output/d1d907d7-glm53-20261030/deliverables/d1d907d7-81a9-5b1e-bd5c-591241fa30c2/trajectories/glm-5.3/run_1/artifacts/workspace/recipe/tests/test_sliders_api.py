"""The tests of the API of the sliders."""
from sqlalchemy.orm.exc import NoResultFound

from app.api.test import APIClient, TestCase
from core.models import Slider, get_user_model
from core.urls import reverse

SLIDERS_URL = reverse('recipe:slider-list')
SLIDERS_URL_ME = '{}{}'.format(SLIDERS_URL, '?me=true')


def detail_url(id=1):
    return reverse('recipe:slider-detail', args=[id])


class PublicSliderApiTest(TestCase):
    """The sliders of the site, for anyone."""

    def setUp(self):
        self.user = get_user_model().objects.create_user(
            'test1@hotmail.com',
            '123qwe',
        )
        self.client = APIClient()

    def test_list_not_login_requried(self):
        res = self.client.get(SLIDERS_URL)
        self.assertEqual(res.status_code, 404)

    def test_404_slider_login_not_required(self):
        url = detail_url(1)
        with self.assertRaises(NoResultFound):
            self.client.get(url)

    def test_dont_create_slider(self):
        content = {
            'title': 'How to update for dictionary',
            'description': 'Bla bla bla',
            'link': 'https:/www.pythontr.com',
            'user': [self.user.id],
        }
        res = self.client.post(SLIDERS_URL, content)
        self.assertEqual(res.status_code, 401)

    def test_get_slider(self):
        slider = Slider.objects.create(
            title='How to update for dictionary',
            description='Bla bla bla',
            link='https:/www.pythontr.com',
            is_active=True,
        )
        url = detail_url(slider.id)

        res = self.client.get(url)
        self.assertEqual(res.status_code, 200)


class PrivateSliderApiTest(TestCase):
    """The sliders of the site, for a user of the site."""

    def setUp(self):
        self.user = get_user_model().objects.create_user(
            'test12@hotmail.com',
            '123qwe',
        )
        self.client = APIClient()
        self.client.force_authenticate(self.user)

    def test_create_slider(self):
        content = {
            'title': 'How to update for dictionary',
            'description': 'Bla bla bla',
            'link': 'https:/www.pythontr.com',
            'user': [self.user.id],
        }

        res = self.client.post(SLIDERS_URL, content)
        self.assertEqual(res.status_code, 201)

    def test_update_slider(self):
        slider = Slider.objects.create(
            title='How to update for dictionary',
            description='Bla bla bla',
            link='https:/www.pythontr.com',
            is_active=True,
            user=self.user,
        )
        content = {
            'id': slider.id,
            'title': 'Deneme',
            'description': 'Bla bla bla',
            'link': 'https:/www.pythontr.com',
            'user': [self.user.id],
        }
        url = detail_url(slider.id)

        res = self.client.put(url, content)
        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.data['title'], content['title'])

    def test_dont_delete_slider(self):
        slider = Slider.objects.create(
            title='How to update for dictionary',
            description='Bla bla bla',
            link='https:/www.pythontr.com',
            is_active=True,
            user=self.user,
        )
        url = detail_url(slider.id)

        res = self.client.delete(url)
        self.assertEqual(res.status_code, 405)

    def test_filter_me_get(self):
        different_user = get_user_model().objects.create_user(
            'differentuser@hotmail.com',
            '123qwe',
        )

        Slider.objects.create(
            title='How to update for dictionary',
            description='Bla bla bla',
            link='https:/www.pythontr.com',
            is_active=True,
            user=self.user,
        )
        Slider.objects.create(
            title='Python for and wihle syntax',
            description='Bla bla bla',
            link='https:/www.pythontr.com',
            is_active=True,
            user=different_user,
        )
        Slider.objects.create(
            title='Mongoos and Nodejs',
            description='Bla bla bla',
            link='https:/www.pythontr.com',
            is_active=True,
            user=self.user,
        )
        res = self.client.get(SLIDERS_URL_ME)
        self.assertEqual(res.status_code, 200)
        self.assertEqual(len(res.data), 2)
