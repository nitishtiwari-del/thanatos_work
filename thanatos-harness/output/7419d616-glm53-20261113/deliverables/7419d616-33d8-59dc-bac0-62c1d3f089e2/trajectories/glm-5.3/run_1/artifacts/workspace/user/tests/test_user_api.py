"""The account routes, driven the way a client drives them."""

import pytest

from app import security
from core.models import User

CREATE_USER_URL = '/api/user/create/'
TOKEN_URL = '/api/user/token/'
ME_URL = '/api/user/me/'


def create_via_api(client, database, email='test@hotmail.com',
                   password='123qwe', **fields):
    """Register an account the way a client registers one."""
    response = client.post(CREATE_USER_URL, json={
        'email': email, 'password': password,
        'confirm_password': password,
        'username': fields.pop('username', email.split('@')[0]),
        **fields,
    })
    account = database.query(User).filter_by(email=email).one()
    return response, account


def mint_link(account):
    """The reset link the mailed confirmation carries."""
    uid = security.urlsafe_base64_encode(str(account.pk).encode())
    token = security.default_token_generator.make_token(account)
    return uid, token


class TestPublicUserApi:
    """The routes an unidentified caller reaches."""

    def test_create_valid_user_success(self, client, database):
        payload = {
            'email': 'test@hotmail.com',
            'password': '123qwe',
            'confirm_password': '123qwe',
            'name': 'huseyin',
            'username': 'huseyin',
        }
        response = client.post(CREATE_USER_URL, json=payload)
        assert response.status_code == 201

        account = database.query(User).filter_by(
            email=payload['email']).one()
        assert account.check_password(payload['password'])
        assert 'password' not in response.json()

    def test_user_exists(self, client, create_user):
        create_user(email='test@hotmail.com', password='123qwe')

        response = client.post(CREATE_USER_URL, json={
            'email': 'test@hotmail.com', 'password': '123qwe',
            'confirm_password': '123qwe',
        })

        assert response.status_code == 400

    def test_password_too_short(self, client, database):
        response = client.post(CREATE_USER_URL, json={
            'email': 'test@hotmail.com', 'password': '32',
            'confirm_password': '32',
        })

        assert response.status_code == 400
        assert database.query(User).filter_by(
            email='test@hotmail.com').count() == 0

    def test_create_token_for_user(self, log_in):
        response, _account, key = log_in(
            email='test@hotmail.com', password='123qwe')

        assert response.status_code == 200
        assert 'token' in response.json()

    def test_create_token_invalid_credentials(self, client, create_user):
        create_user(email='test@hotmail.com', password='reettyy')

        response = client.post(TOKEN_URL, json={
            'email': 'test@hotmail.com', 'password': 'wrong',
        })

        assert response.status_code == 400
        assert 'token' not in response.json()

    def test_create_token_no_user(self, client):
        response = client.post(TOKEN_URL, json={
            'email': 'test@hotmail.com', 'password': 'rttewwr',
        })

        assert response.status_code == 400
        assert 'token' not in response.json()

    def test_create_token_missing_field(self, client):
        response = client.post(TOKEN_URL, json={
            'email': 'one', 'password': '',
        })

        assert response.status_code == 400
        assert 'token' not in response.json()

    def test_retrieve_user_unauthorized(self, client):
        response = client.get(ME_URL)

        assert response.status_code == 401


class TestPrivateUserApi:
    """The routes an identified caller reaches."""

    @pytest.fixture
    def caller(self, log_in):
        _response, account, key = log_in(
            email='test@hotmail.com', username='ozdemir',
            name='ozdemir', password='123qwe')
        return account, key

    @pytest.fixture
    def speak(self, client, caller):
        account, key = caller

        def speak(method, url, **payload):
            return client.request(method, url, json=payload or None, headers={
                'Authorization': 'Token %s' % key,
            })
        return speak

    def test_retrieve_profile_success(self, speak, caller):
        account, _key = caller
        response = speak('GET', ME_URL)

        assert response.status_code == 200
        assert response.json()['email'] == account.email

    def test_post_me_not_allowed(self, speak):
        response = speak('POST', ME_URL)

        assert response.status_code == 405

    def test_update_user_profile(self, database, speak, caller):
        account, _key = caller
        payload = {'name': 'yeni isim', 'password': '123qwe',
                   'confirm_password': '123qwe', 'current_password': '123qwe'}

        response = speak('PATCH', ME_URL, **payload)

        database.expire_all()
        assert response.status_code == 200
        assert account.name == payload['name']
        assert account.check_password(payload['password'])


class TestActivationApi:
    """The activation and reset flows, driven the way a link drives them."""

    ACTIVATE_URL = '/api/user/activate/%s/'
    RESET_URL = '/api/user/reset-password/'
    CONFIRM_URL = '/api/user/reset-password/confirm/'

    @pytest.fixture
    def registered(self, client, database):
        from core.models import ActivationCode

        _response, account = create_via_api(client, database)
        code = database.query(ActivationCode).filter_by(
            user_id=account.pk, is_used=False).one().code
        return account, code

    def test_activate_once(self, client, database, registered):
        account, code = registered

        response = client.get(self.ACTIVATE_URL % code)
        database.expire_all()

        assert response.status_code == 200
        assert account.is_active is True

        response = client.get(self.ACTIVATE_URL % code)
        assert response.status_code == 400

    def test_activate_unknown_code(self, client):
        response = client.get(self.ACTIVATE_URL %
                              '21627e79-f788-458a-b970-9cd69cdadd51')

        assert response.status_code == 400

    def test_resend_activation(self, client, database, registered):
        account, _code = registered

        response = client.post('/api/user/resend-activation/', json={
            'email': account.email})

        assert response.status_code == 200

    def test_resend_unknown_address(self, client):
        response = client.post('/api/user/resend-activation/', json={
            'email': 'nobody@hotmail.com'})

        assert response.status_code == 400

    def test_reset_known_address(self, client, create_user):
        _response, account = create_user(email='reset@hotmail.com',
                                         password='123qwe')

        response = client.post(self.RESET_URL, json={
            'email': account.email})

        assert response.status_code == 200

    def test_reset_unknown_address(self, client):
        response = client.post(self.RESET_URL, json={
            'email': 'nobody@hotmail.com'})

        assert response.status_code == 400
        assert response.json() == {'email': {'error': 'email_not_found'}}

    def test_the_link_reports_valid(self, client, database, registered):
        account, _code = registered
        uid, token = mint_link(account)

        response = client.get('%s%s/%s/' % (self.CONFIRM_URL, uid, token))

        assert response.status_code == 200
        assert response.json() == {'valid': True}

    def test_a_tampered_token_is_refused(self, client, database, registered):
        account, _code = registered
        uid, _token = mint_link(account)

        response = client.get('%s%s/abc-1/' % (self.CONFIRM_URL, uid))

        assert response.status_code == 400
        assert response.json() == {'error': 'invalid_token_or_expired'}

    def test_an_unreadable_identifier_is_refused(
            self, client, database, registered):
        account, _code = registered
        _uid, token = mint_link(account)

        response = client.get('%szzz/%s/' % (self.CONFIRM_URL, token))

        assert response.status_code == 400
        assert response.json() == {'error': 'invalid_link'}

    def test_the_registration_without_arguments_raises(self, client):
        response = client.get(self.CONFIRM_URL)

        assert response.status_code == 500

    def test_confirm_sets_the_password(self, client, database, registered):
        account, _code = registered
        uid, token = mint_link(account)

        response = client.post(self.CONFIRM_URL, json={
            'password': 'newpassword', 'confirm_password': 'newpassword',
            'token': token, 'uidb64': uid,
        })
        database.expire_all()

        assert response.status_code == 200
        assert account.check_password('newpassword')

    def test_a_short_password_is_refused_first(
            self, client, database, registered):
        account, _code = registered
        uid, token = mint_link(account)

        response = client.post(self.CONFIRM_URL, json={
            'password': '123', 'confirm_password': '123',
            'token': token, 'uidb64': uid,
        })

        assert response.status_code == 400
        assert response.json() == {'password': [
            'Bu alanın en az 8 karakter barındırdığından emin olun.']}

    def test_a_mismatched_confirmation_is_refused_first(
            self, client, database, registered):
        account, _code = registered
        uid, token = mint_link(account)

        response = client.post(self.CONFIRM_URL, json={
            'password': 'newpassword', 'confirm_password': 'other',
            'token': token, 'uidb64': uid,
        })

        assert response.status_code == 400
        assert response.json() == {
            'confirm_password': ['passwords_do_not_match']}

    def test_a_broken_identifier_is_the_non_field_error(
            self, client, database, registered):
        account, _code = registered
        _uid, token = mint_link(account)

        response = client.post(self.CONFIRM_URL, json={
            'password': 'newpassword', 'confirm_password': 'newpassword',
            'token': token, 'uidb64': 'zzz',
        })

        assert response.status_code == 400
        assert response.json() == {'error': ['invalid_link']}

    def test_the_link_stops_working_once_the_password_changes(
            self, client, database, registered):
        account, _code = registered
        uid, token = mint_link(account)
        client.post(self.CONFIRM_URL, json={
            'password': 'newpassword', 'confirm_password': 'newpassword',
            'token': token, 'uidb64': uid,
        })

        response = client.get('%s%s/%s/' % (self.CONFIRM_URL, uid, token))

        assert response.status_code == 400
        assert response.json() == {'error': 'invalid_token_or_expired'}
