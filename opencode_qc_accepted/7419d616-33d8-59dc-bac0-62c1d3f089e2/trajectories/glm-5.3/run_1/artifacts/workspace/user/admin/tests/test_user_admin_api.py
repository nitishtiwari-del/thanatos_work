"""The staff routes, driven the way a client drives them."""

import pytest

from core.models import User

USERS_URL = '/api/user/admin/users/'


def detail_url(pk):
    """The detail address of one account."""
    return USERS_URL + '%s/' % pk


class TestUserAdminApi:
    """The staff routes, reached by a staff caller."""

    @pytest.fixture
    def staff(self, client, database, log_in):
        _response, account, key = log_in(email='admin@example.com',
                                         password='testpass123')
        account.is_staff = True
        account.is_superuser = True
        account.save(database)
        database.commit()
        return account, key

    @pytest.fixture
    def regular(self, database):
        account = User.objects.create_user(
            database, email='user@example.com', password='testpass123',
            username='user', name='Test User')
        database.commit()
        return account

    def test_list_users(self, client, staff):
        _account, key = staff
        response = client.get(USERS_URL, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200
        assert len(response.json()['results']) >= 1

    def test_user_detail(self, client, staff, regular):
        _account, key = staff
        response = client.get(detail_url(regular.pk), headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200
        assert response.json()['email'] == regular.email
        assert response.json()['name'] == regular.name

    def test_create_user_is_not_allowed(self, client, staff):
        _account, key = staff
        payload = {
            'email': 'newuser@example.com',
            'password': 'testpass123',
            'name': 'New User',
        }
        response = client.post(USERS_URL, json=payload, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 405

    def test_update_user(self, client, database, staff, regular):
        _account, key = staff
        payload = {
            'is_active': True,
        }
        response = client.patch(detail_url(regular.pk), json=payload,
                                headers={'Authorization': 'Token %s' % key})

        assert response.status_code == 200
        database.expire_all()
        assert regular.is_active is True

    def test_delete_user(self, client, database, staff, regular):
        _account, key = staff
        response = client.delete(detail_url(regular.pk), headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 204
        database.expire_all()
        assert database.query(User).filter_by(
            id=regular.pk).count() == 1
        assert regular.is_delete is True
