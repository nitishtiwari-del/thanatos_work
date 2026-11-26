"""Who the caller is, and what that lets them reach."""

import json
from urllib.parse import quote

from conftest import authorize, make_user

ARTICLES_URL = '/api/recipe/articles/'
ME_URL = '/api/user/me/'
USERS_URL = '/api/user/admin/users/'


def test_the_first_scheme_of_a_route_decides_a_missing_credential(client):
    res = client.get(ME_URL)

    assert res.status_code == 401
    assert res.headers['www-authenticate'] == 'Token'
    assert res.json() == {'detail': 'Giriş bilgileri verilmedi.'}

    res = client.get(USERS_URL)

    assert res.status_code == 403
    assert 'www-authenticate' not in res.headers
    assert res.json() == {'detail': 'Giriş bilgileri verilmedi.'}


def test_a_token_that_belongs_to_nobody(client):
    res = client.get(ME_URL, headers={'Authorization': 'Token deadbeef'})

    assert res.status_code == 401
    assert res.json() == {'detail': 'Geçersiz token.'}


def test_a_token_of_an_inactive_account(client, session):
    user = make_user(session, 'sleepy@pythontr.com', username='sleepy')
    authorize(client, session, user)
    user.is_active = False
    session.commit()

    res = client.get(ME_URL)

    assert res.status_code == 401
    assert res.json() == {
        'detail': 'Kullanıcı aktif değil ya da silinmiş.',
    }


def test_a_header_without_a_token(client):
    res = client.get(ME_URL, headers={'Authorization': 'Token'})

    assert res.json() == {
        'detail': 'Geçersiz token başlığı. Kimlik bilgileri eksik.',
    }


def test_a_header_with_a_space_in_its_token(client):
    res = client.get(ME_URL, headers={'Authorization': 'Token a b'})

    assert res.json() == {
        'detail': "Geçersiz token başlığı. Token'da boşluk olmamalı.",
    }


def test_another_scheme_leaves_the_caller_anonymous(client):
    res = client.get(ME_URL, headers={'Authorization': 'Bearer abc'})

    assert res.status_code == 401
    assert res.json() == {'detail': 'Giriş bilgileri verilmedi.'}


def test_a_session_cookie_never_identifies_anybody(client):
    cookie = quote(json.dumps({'token': 'abcdef'}))

    res = client.get(USERS_URL, cookies={'session': cookie})

    assert res.status_code == 403
    assert res.json() == {'detail': 'Geçersiz token.'}


def test_a_token_that_is_not_a_string_in_the_cookie(client):
    cookie = quote(json.dumps({'token': 42}))

    res = client.get(USERS_URL, cookies={'session': cookie})

    assert res.status_code == 403
    assert res.json() == {'detail': 'Geçersiz token formatı.'}


def test_an_unreadable_cookie_leaves_the_caller_anonymous(client):
    res = client.get(USERS_URL, cookies={'session': 'not-json'})

    assert res.status_code == 403
    assert res.json() == {'detail': 'Giriş bilgileri verilmedi.'}


def test_an_unsupported_verb_is_refused_before_it_is_read(client, session,
                                                          user):
    res = client.post(ME_URL, json={})

    assert res.status_code == 401

    authorize(client, session, user)
    res = client.post(ME_URL, json={})

    assert res.status_code == 405
    assert res.json() == {'detail': '"POST" metoduna izin verilmiyor.'}
    assert res.headers['allow'] == 'GET, PUT, PATCH, HEAD, OPTIONS'


def test_options_is_subject_to_the_same_check(client, session, user):
    assert client.options(ARTICLES_URL).status_code == 401

    authorize(client, session, user)
    res = client.options(ARTICLES_URL)

    assert res.status_code == 200
    assert res.json()['name'] == 'Article'
    assert res.json()['renders'] == ['application/json', 'text/html']
