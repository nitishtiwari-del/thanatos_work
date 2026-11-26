"""The accounts of the user API."""

from datetime import timedelta

import pytest

from conftest import authorize, make_user

from app.security import default_token_generator, urlsafe_base64_encode
from app.utils import now
from core.models import ActivationCode, User

CREATE_USER_URL = '/api/user/create/'
TOKEN_URL = '/api/user/token/'
ME_URL = '/api/user/me/'
ACTIVATE_URL = '/api/user/activate/{}/'
RESEND_URL = '/api/user/resend-activation/'
RESET_URL = '/api/user/reset-password/'
RESET_CONFIRM_URL = '/api/user/reset-password/confirm/'


def test_creating_an_account_publishes_what_it_may(client, outbox):
    res = client.post(CREATE_USER_URL, json={
        'email': 'Huseyin@PYTHONTR.com',
        'password': '123qwe',
        'confirm_password': '123qwe',
        'name': 'Huseyin',
        'is_staff': True,
    })

    assert res.status_code == 201
    assert list(res.json()) == [
        'email', 'username', 'name', 'surname', 'image', 'about_me',
        'linkedin', 'github', 'is_notification_email', 'image_url', 'slug',
        'is_staff',
    ]
    assert res.json()['email'] == 'Huseyin@pythontr.com'
    assert res.json()['username'] == 'Huseyin'
    assert res.json()['is_staff'] is False
    assert len(outbox) == 1
    assert outbox[0].subject == 'welcome_to_www'
    assert outbox[0].body == 'welcome_to_www_message'


def test_a_new_account_is_inactive_and_has_an_activation_code(client,
                                                              session):
    client.post(CREATE_USER_URL, json={
        'email': 'huseyin@pythontr.com', 'password': '123qwe',
        'confirm_password': '123qwe',
    })

    user = session.scalars(
        User.__table__.select().where(
            User.__table__.c.email == 'huseyin@pythontr.com')
    ).first()
    assert user is not None
    code = session.query(ActivationCode).one()
    assert code.is_used is False


def test_a_password_needs_a_matching_confirmation(client):
    res = client.post(CREATE_USER_URL, json={
        'email': 'huseyin@pythontr.com', 'password': '123qwe',
    })

    assert res.status_code == 400
    assert res.json() == {
        'confirm_password': ['please_confirm_your_password'],
    }

    res = client.post(CREATE_USER_URL, json={
        'email': 'huseyin@pythontr.com', 'password': '123qwe',
        'confirm_password': 'other',
    })

    assert res.json() == {'confirm_password': ['passwords_do_not_match']}


def test_a_taken_address_is_refused(client, session, user):
    res = client.post(CREATE_USER_URL, json={
        'email': user.email, 'password': '123qwe',
        'confirm_password': '123qwe',
    })

    assert res.status_code == 400
    assert res.json() == {
        'email': ['Bu email alanına sahip user zaten mevcut.'],
    }


def test_a_short_password_is_accepted(client):
    res = client.post(CREATE_USER_URL, json={
        'email': 'huseyin@pythontr.com', 'password': '12345',
        'confirm_password': '12345',
    })

    assert res.status_code == 201


def test_the_token_route(client, session, user):
    res = client.post(TOKEN_URL, json={'email': user.email,
                                       'password': 'testpass123'})

    assert res.status_code == 200
    assert list(res.json()) == ['token']
    assert len(res.json()['token']) == 40
    assert res.headers['allow'] == 'POST, OPTIONS'


def test_a_token_is_handed_out_again_unchanged(client, session, user):
    first = client.post(TOKEN_URL, json={'email': user.email,
                                         'password': 'testpass123'}).json()
    second = client.post(TOKEN_URL, json={'email': user.email,
                                          'password': 'testpass123'}).json()

    assert first == second


def test_an_inactive_account_gets_no_token(client, session):
    user = make_user(session, 'sleepy@pythontr.com', username='sleepy',
                     is_active=False)

    res = client.post(TOKEN_URL, json={'email': user.email,
                                       'password': 'testpass123'})

    assert res.status_code == 400
    assert res.json() == {
        'non_field_errors': [
            'unable_to_authenticate_with_provided_credentials',
        ],
    }


def test_a_missing_password_is_refused(client):
    res = client.post(TOKEN_URL, json={'email': 'one', 'password': ''})

    assert res.status_code == 400
    assert res.json() == {'password': ['Bu alan boş bırakılmamalı.']}


def test_the_account_of_the_caller(client, session, user):
    assert client.get(ME_URL).status_code == 401

    authorize(client, session, user)
    res = client.get(ME_URL)

    assert res.status_code == 200
    assert res.json()['email'] == user.email
    assert res.headers['allow'] == 'GET, PUT, PATCH, HEAD, OPTIONS'


def test_a_whole_rewrite_demands_the_address_and_a_password(client, session,
                                                            user):
    authorize(client, session, user)

    res = client.put(ME_URL, json={'name': 'Yeni'})

    assert res.status_code == 400
    assert res.json() == {
        'email': ['Bu alan zorunlu.'],
        'password': ['Bu alan zorunlu.'],
    }


def test_changing_the_password_demands_the_current_one(client, session,
                                                       user):
    authorize(client, session, user)

    res = client.patch(ME_URL, json={'password': 'yenisifre',
                                     'confirm_password': 'yenisifre'})

    assert res.json() == {
        'current_password': ['please_enter_your_current_password'],
    }

    res = client.patch(ME_URL, json={'password': 'yenisifre',
                                     'confirm_password': 'yenisifre',
                                     'current_password': 'wrong'})

    assert res.json() == {
        'current_password': ['current_password_is_incorrect'],
    }

    res = client.patch(ME_URL, json={'name': 'Yeni',
                                     'password': 'yenisifre',
                                     'confirm_password': 'yenisifre',
                                     'current_password': 'testpass123'})

    assert res.status_code == 200
    assert res.json()['name'] == 'Yeni'
    session.expire_all()
    assert session.get(User, user.id).check_password('yenisifre')


def test_a_plain_caller_may_not_raise_their_own_staff_flag(client, session,
                                                           user):
    authorize(client, session, user)

    res = client.patch(ME_URL, json={'is_staff': True})

    assert res.status_code == 400
    assert res.json() == {
        'is_staff': ['only_staff_can_modify_staff_status'],
    }


def test_activating_an_account(client, session):
    user = make_user(session, 'sleepy@pythontr.com', username='sleepy',
                     is_active=False)
    code = ActivationCode.create_activation_code(session, user)

    res = client.get(ACTIVATE_URL.format(code.code))

    assert res.status_code == 200
    assert res.json() == {'message': 'account_activated_successfully'}
    assert res.headers['allow'] == 'GET, HEAD, OPTIONS'
    session.expire_all()
    assert session.get(User, user.id).is_active is True

    res = client.get(ACTIVATE_URL.format(code.code))

    assert res.status_code == 400
    assert res.json() == {'error': 'activation_code_is_invalid'}


def test_an_expired_code_leaves_the_account_alone(client, session):
    user = make_user(session, 'sleepy@pythontr.com', username='sleepy',
                     is_active=False)
    code = ActivationCode.create_activation_code(session, user)
    code.expires_at = now() - timedelta(hours=1)
    session.commit()

    res = client.get(ACTIVATE_URL.format(code.code))

    assert res.status_code == 400
    assert res.json() == {'error': 'activation_code_is_expired'}
    session.expire_all()
    assert session.get(User, user.id).is_active is False


def test_a_segment_that_is_not_a_uuid_misses_the_route(client):
    res = client.get(ACTIVATE_URL.format('not-a-uuid'))

    assert res.status_code == 404
    assert res.headers['content-type'] == 'text/html; charset=utf-8'


def test_a_fresh_code_retires_the_previous_one(client, session, outbox):
    user = make_user(session, 'sleepy@pythontr.com', username='sleepy',
                     is_active=False)
    first = ActivationCode.create_activation_code(session, user)

    res = client.post(RESEND_URL, json={'email': user.email})

    assert res.status_code == 200
    assert res.json() == {'message': 'new_activation_code_sent'}
    assert outbox[-1].subject == 'new_activation_code_title'
    session.expire_all()
    assert session.get(ActivationCode, first.id).is_used is True


@pytest.mark.parametrize('email', ['user@pythontr.com',
                                   'nobody@pythontr.com'])
def test_an_active_or_unknown_address_gets_no_code(client, session, user,
                                                   email):
    res = client.post(RESEND_URL, json={'email': email})

    assert res.status_code == 400
    assert res.json() == {'error': 'user_not_found_with_active_code'}


def test_the_reset_mails_a_known_address(client, session, user, outbox):
    res = client.post(RESET_URL, json={'email': user.email})

    assert res.status_code == 200
    assert res.json() == {
        'message': 'password_reset_success_message_link_sent',
    }
    assert outbox[-1].subject == 'password_reset_title'


def test_an_unknown_address_nests_one_level(client, outbox):
    res = client.post(RESET_URL, json={'email': 'nobody@pythontr.com'})

    assert res.status_code == 400
    assert res.json() == {'email': {'error': 'email_not_found'}}
    assert outbox == []


def test_a_reset_link_reports_itself(client, session, user):
    token = default_token_generator.make_token(user)
    uidb64 = urlsafe_base64_encode(str(user.pk).encode())

    res = client.get(f'{RESET_CONFIRM_URL}{uidb64}/{token}/')

    assert res.status_code == 200
    assert res.json() == {'valid': True}
    assert res.headers['allow'] == 'GET, POST, HEAD, OPTIONS'

    res = client.get(f'{RESET_CONFIRM_URL}{uidb64}/{token}x/')

    assert res.status_code == 400
    assert res.json() == {'error': 'invalid_token_or_expired'}

    res = client.get(f'{RESET_CONFIRM_URL}not-base64/{token}/')

    assert res.status_code == 400
    assert res.json() == {'error': 'invalid_link'}


def test_the_reset_replaces_the_password_once(client, session, user):
    token = default_token_generator.make_token(user)
    uidb64 = urlsafe_base64_encode(str(user.pk).encode())
    payload = {'password': 'yenisifre', 'confirm_password': 'yenisifre',
               'token': token, 'uidb64': uidb64}

    res = client.post(RESET_CONFIRM_URL, json=payload)

    assert res.status_code == 200
    assert res.json() == {'message': 'password_reset_success_message'}
    session.expire_all()
    assert session.get(User, user.id).check_password('yenisifre')

    res = client.post(RESET_CONFIRM_URL, json=payload)

    assert res.status_code == 400
    assert res.json() == {'error': ['invalid_link_or_expired']}


def test_a_short_password_is_refused_before_the_token_is_read(client,
                                                              session,
                                                              user):
    res = client.post(RESET_CONFIRM_URL, json={
        'password': 'kısa', 'confirm_password': 'kısa',
        'token': 'nonsense', 'uidb64': 'nonsense',
    })

    assert res.status_code == 400
    assert res.json() == {
        'password': ['Bu alanın en az 8 karakter barındırdığından emin '
                     'olun.'],
    }


def test_a_broken_identifier_is_a_non_field_error(client, session, user):
    res = client.post(RESET_CONFIRM_URL, json={
        'password': 'yenisifre', 'confirm_password': 'yenisifre',
        'token': 'nonsense', 'uidb64': 'not-base64',
    })

    assert res.status_code == 400
    assert res.json() == {'error': ['invalid_link']}


def test_the_confirmation_route_without_arguments_raises(client):
    res = client.get(RESET_CONFIRM_URL)

    assert res.status_code == 500
    assert res.headers['content-type'] == 'text/html; charset=utf-8'
