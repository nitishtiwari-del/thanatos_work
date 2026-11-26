"""The slider routes, driven the way a client drives them."""

import pytest

from core.models import Slider

SLIDERS_URL = '/api/recipe/sliders/'
SLIDERS_URL_ME = SLIDERS_URL + '?me=true'


def detail_url(pk):
    """The detail address of one slider."""
    return SLIDERS_URL + '%s/' % pk


class TestPublicSliderApi:
    """The slider routes, reached without credentials."""

    @pytest.fixture
    def author(self, log_in):
        _response, account, key = log_in(email='test1@hotmail.com',
                                         password='123qwe')
        return account, key

    def test_list_not_login_required(self, client):
        response = client.get(SLIDERS_URL)

        assert response.status_code == 404

    def test_404_slider_login_not_required(self, client):
        response = client.get(detail_url(1))

        assert response.status_code == 500

    def test_dont_create_slider(self, client, author):
        _account, _key = author
        response = client.post(SLIDERS_URL, json={
            'title': 'How to update for dictionary',
            'description': 'Bla bla bla',
            'link': 'https:/www.pythontr.com',
        })

        assert response.status_code == 401

    def test_get_slider(self, client, database, author):
        _account, _key = author
        slider = Slider(
            title='How to update for dictionary',
            description='Bla bla bla',
            link='https:/www.pythontr.com',
            is_active=True,
        ).save(database)
        database.commit()

        response = client.get(detail_url(slider.pk))

        assert response.status_code == 200


class TestPrivateSliderApi:
    """The slider routes, reached with credentials."""

    @pytest.fixture
    def author(self, log_in):
        _response, account, key = log_in(email='test12@hotmail.com',
                                         password='123qwe')
        return account, key

    def test_create_slider(self, client, author):
        _account, key = author
        response = client.post(SLIDERS_URL, json={
            'title': 'How to update for dictionary',
            'description': 'Bla bla bla',
            'link': 'https:/www.pythontr.com',
        }, headers={'Authorization': 'Token %s' % key})

        assert response.status_code == 201

    def test_update_slider(self, client, database, author):
        account, key = author
        slider = Slider(
            title='How to update for dictionary',
            description='Bla bla bla',
            link='https:/www.pythontr.com',
            is_active=True,
            user_id=account.pk,
        ).save(database)
        database.commit()

        content = {
            'id': slider.pk,
            'title': 'Deneme',
            'description': 'Bla bla bla',
            'link': 'https:/www.pythontr.com',
        }

        response = client.put(detail_url(slider.pk), json=content, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200
        assert response.json()['title'] == content['title']

    def test_dont_delete_slider(self, client, database, author):
        account, key = author
        slider = Slider(
            title='How to update for dictionary',
            description='Bla bla bla',
            link='https:/www.pythontr.com',
            is_active=True,
            user_id=account.pk,
        ).save(database)
        database.commit()

        response = client.delete(detail_url(slider.pk), headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 405

    def test_filter_me_get(self, client, database, log_in):
        _response, account, key = log_in(email='test12@hotmail.com',
                                         password='123qwe')
        _response, different, _key = log_in(
            email='differentuser@hotmail.com', password='123qwe')
        for title, owner in (('How to update for dictionary', account),
                             ('Python for and wihle syntax', different),
                             ('Mongoos and Nodejs', account)):
            Slider(
                title=title, description='Bla bla bla',
                link='https:/www.pythontr.com',
                is_active=True, user_id=owner.pk,
            ).save(database)
        database.commit()

        response = client.get(SLIDERS_URL_ME, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200
        assert len(response.json()['results']) == 2
