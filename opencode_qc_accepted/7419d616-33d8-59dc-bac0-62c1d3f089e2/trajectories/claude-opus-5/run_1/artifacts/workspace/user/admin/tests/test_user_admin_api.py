"""The directory of the accounts, for a member of staff."""

from conftest import authorize, make_user

from core.models import User

USERS_URL = '/api/user/admin/users/'
INDEX_URL = '/api/user/admin/'


def detail_url(key):
    return f'{USERS_URL}{key}/'


def test_the_index_names_the_collections_it_serves(client):
    res = client.get(INDEX_URL)

    assert res.status_code == 200
    assert res.json() == {
        'users': 'http://testserver/api/user/admin/users/',
        'page-visits': 'http://testserver/api/user/admin/page-visits/',
    }
    assert res.headers['allow'] == 'GET, HEAD, OPTIONS'


def test_the_staff_flag_is_checked_before_any_lookup(client, session, user):
    res = client.get(detail_url(4242))

    assert res.status_code == 403
    assert res.json() == {'detail': 'Giriş bilgileri verilmedi.'}
    assert 'www-authenticate' not in res.headers

    authorize(client, session, user)
    res = client.get(detail_url(4242))

    assert res.status_code == 403
    assert res.json() == {
        'detail': 'Bu işlemi yapmak için izniniz bulunmuyor.',
    }


def test_the_directory_lists_newest_first(client, session, staff_user, user):
    authorize(client, session, staff_user)

    document = client.get(USERS_URL).json()

    assert [row['username'] for row in document['results']] == ['user',
                                                                'staff']
    assert list(document['results'][0]) == [
        'id', 'username', 'email', 'name', 'surname', 'image', 'is_active',
        'is_staff', 'is_ban', 'is_delete', 'created_at', 'updated_at',
    ]
    assert client.get(USERS_URL).headers['allow'] == 'GET'


def test_the_detail_document_adds_about_me(client, session, staff_user,
                                           user):
    authorize(client, session, staff_user)

    document = client.get(detail_url(user.id)).json()

    assert list(document) == [
        'id', 'username', 'email', 'name', 'surname', 'image', 'about_me',
        'is_active', 'is_staff', 'is_ban', 'is_delete', 'created_at',
        'updated_at',
    ]
    assert client.get(detail_url(user.id)).headers['allow'] == \
        'GET, PATCH, DELETE'


def test_the_search_covers_the_address_and_the_names(client, session,
                                                     staff_user):
    make_user(session, 'ali@pythontr.com', username='ali', name='Ali')
    make_user(session, 'veli@pythontr.com', username='veli', surname='Veli')
    authorize(client, session, staff_user)

    found = client.get(f'{USERS_URL}?search=ali').json()['results']

    assert sorted(row['username'] for row in found) == ['ali']

    found = client.get(f'{USERS_URL}?search=veli').json()['results']

    assert sorted(row['username'] for row in found) == ['veli']


def test_the_flags_filter_both_ways(client, session, staff_user):
    make_user(session, 'sleepy@pythontr.com', username='sleepy',
              is_active=False)
    authorize(client, session, staff_user)

    assert client.get(f'{USERS_URL}?is_active=true').json()['count'] == 1
    assert client.get(f'{USERS_URL}?is_active=1').json()['count'] == 1
    assert client.get(f'{USERS_URL}?is_active=false').json()['count'] == 1
    assert client.get(f'{USERS_URL}?is_active=0').json()['count'] == 1
    assert client.get(f'{USERS_URL}?is_active=maybe').json()['count'] == 2


def test_a_search_and_a_flag_combine(client, session, staff_user):
    make_user(session, 'sleepy@pythontr.com', username='sleepy',
              is_active=False)
    authorize(client, session, staff_user)

    found = client.get(
        f'{USERS_URL}?search=sleepy&is_active=false').json()['results']

    assert [row['username'] for row in found] == ['sleepy']


def test_a_patch_answers_with_the_four_flags(client, session, staff_user,
                                             user):
    authorize(client, session, staff_user)

    res = client.patch(detail_url(user.id), json={'is_ban': True})

    assert res.status_code == 200
    assert res.json() == {'is_active': True, 'is_staff': False,
                          'is_ban': True, 'is_delete': False}


def test_the_caller_may_not_touch_their_own_account(client, session,
                                                    staff_user):
    authorize(client, session, staff_user)

    res = client.patch(detail_url(staff_user.id), json={'is_ban': True})

    assert res.status_code == 400
    assert res.json() == {'error': 'you_cannot_modify_your_own_account'}

    res = client.delete(detail_url(staff_user.id))

    assert res.status_code == 400
    assert res.json() == {'error': 'you_cannot_delete_your_own_account'}


def test_a_deleted_account_stays_listed(client, session, staff_user, user):
    authorize(client, session, staff_user)

    res = client.delete(detail_url(user.id))

    assert res.status_code == 204
    session.expire_all()
    assert session.get(User, user.id).is_delete is True
    assert client.get(USERS_URL).json()['count'] == 2


def test_an_account_that_is_not_there_raises(client, session, staff_user):
    authorize(client, session, staff_user)

    assert client.get(detail_url(4242)).status_code == 500
