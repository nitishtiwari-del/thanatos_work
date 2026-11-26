"""The sliders of the recipe API."""

from conftest import authorize, make_slider

SLIDERS_URL = '/api/recipe/sliders/'


def detail_url(key):
    return f'{SLIDERS_URL}{key}/'


def test_an_empty_collection_is_not_found(client):
    res = client.get(SLIDERS_URL)

    assert res.status_code == 404
    assert res.json() == {'detail': 'not_found'}


def test_the_document_and_its_order(client, session, user):
    make_slider(session, 'Önce', user_id=user.id)
    make_slider(session, 'Sonra', user_id=user.id)

    results = client.get(SLIDERS_URL).json()['results']

    assert [row['title'] for row in results] == ['Sonra', 'Önce']
    assert list(results[0]) == [
        'id', 'title', 'description', 'link', 'image', 'image_url', 'user',
        'username', 'is_active', 'is_approval', 'approval_user', 'is_delete',
        'created_at', 'updated_at',
    ]


def test_the_collection_hides_inactive_and_deleted_rows(client, session):
    make_slider(session, 'Yayında')
    make_slider(session, 'Kapalı', is_active=False)
    make_slider(session, 'Silinmiş', is_delete=True)

    results = client.get(SLIDERS_URL).json()['results']

    assert [row['title'] for row in results] == ['Yayında']


def test_the_search_narrows_on_the_title(client, session):
    make_slider(session, 'Python afişi')
    make_slider(session, 'Linux afişi')

    results = client.get(f'{SLIDERS_URL}?search=python').json()['results']

    assert [row['title'] for row in results] == ['Python afişi']


def test_a_slider_is_addressed_by_key_only(client, session):
    slider = make_slider(session, 'Bir afiş')

    assert client.get(detail_url(slider.id)).status_code == 200
    assert client.get(detail_url('bir-afis')).status_code == 500


def test_writing_needs_an_identity(client, session, user):
    payload = {'title': 'Yeni afiş'}

    assert client.post(SLIDERS_URL, json=payload).status_code == 401

    authorize(client, session, user)
    res = client.post(SLIDERS_URL, json=payload)

    assert res.status_code == 201
    assert res.json()['user'] == user.id
    assert res.json()['is_active'] is False


def test_the_active_and_deleted_flags_are_not_writable(client, session,
                                                       user):
    authorize(client, session, user)

    res = client.post(SLIDERS_URL, json={'title': 'Yeni afiş',
                                         'is_active': True,
                                         'is_delete': True})

    assert res.json()['is_active'] is False
    assert res.json()['is_delete'] is False


def test_ownership_is_not_enforced_on_a_detail_route(client, session, user,
                                                     other_user):
    slider = make_slider(session, 'Bir afiş', user_id=user.id)
    authorize(client, session, other_user)

    res = client.patch(detail_url(slider.id), json={'title': 'Değişti'})

    assert res.status_code == 200


def test_delete_is_not_allowed(client, session, user):
    slider = make_slider(session, 'Bir afiş', user_id=user.id)
    authorize(client, session, user)

    res = client.delete(detail_url(slider.id))

    assert res.status_code == 405
    assert res.json() == {'detail': '"DELETE" metoduna izin verilmiyor.'}
    assert res.headers['allow'] == 'GET, PUT, PATCH, HEAD, OPTIONS'


def test_an_empty_owner_filter_raises_for_an_anonymous_caller(client,
                                                              session):
    make_slider(session, 'Bir afiş')

    assert client.get(f'{SLIDERS_URL}?me=').status_code == 500
