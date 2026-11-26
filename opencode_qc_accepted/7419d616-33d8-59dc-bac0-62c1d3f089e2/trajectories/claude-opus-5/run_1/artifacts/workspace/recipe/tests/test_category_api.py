"""The categories of the recipe API."""

from conftest import authorize

from core.models import Category

CATEGORIES_URL = '/api/recipe/categories/'


def detail_url(key):
    return f'{CATEGORIES_URL}{key}/'


def test_list_needs_no_credentials(client):
    res = client.get(CATEGORIES_URL)

    assert res.status_code == 200
    assert res.headers['content-type'] == 'application/json'
    assert res.headers['allow'] == 'GET, POST, HEAD, OPTIONS'


def test_list_is_sorted_on_the_full_category_name(client):
    results = client.get(CATEGORIES_URL).json()['results']

    assert [row['name'] for row in results][:2] == ['Haberler',
                                                    'Programlama']
    assert results[0]['categories'] == []


def test_a_category_publishes_its_children(client):
    document = client.get(detail_url(1)).json()

    assert list(document) == [
        'id', 'parent_category', 'name', 'title', 'title_h1', 'description',
        'content', 'slug', 'short_name', 'full_category_name', 'created_at',
        'updated_at', 'categories',
    ]
    assert [child['id'] for child in document['categories']] == \
        [5, 6, 7, 8, 9, 10]
    assert list(document['categories'][0]) == [
        'id', 'parent_category', 'name', 'title', 'title_h1', 'description',
        'content', 'slug', 'short_name', 'full_category_name', 'created_at',
        'updated_at',
    ]


def test_a_category_is_addressed_by_key_or_slug(client):
    assert client.get(detail_url(5)).json()['name'] == 'Python'
    assert client.get(detail_url('python')).json()['id'] == 5


def test_the_seeded_categories_keep_their_text(client):
    document = client.get(detail_url(5)).json()

    assert document['title'] == 'Python Programlama Dili'
    assert document['title_h1'] == 'Python Programlama Dili Hakkında'
    assert document['description'] is None
    assert document['content'] is None
    assert document['full_category_name'] == 'Programlama / Python'


def test_an_empty_search_matches_everything(client):
    assert client.get(f'{CATEGORIES_URL}?search=').json()['count'] == 17
    assert client.get(f'{CATEGORIES_URL}?search=pyt').json()['count'] == 1


def test_creating_a_category_needs_the_staff_flag(client, session, user):
    payload = {'name': 'Rust', 'title': 'Rust Dili', 'title_h1': 'Rust',
               'short_name': 'Rust'}

    assert client.post(CATEGORIES_URL, json=payload).status_code == 401

    authorize(client, session, user)
    assert client.post(CATEGORIES_URL, json=payload).status_code == 403


def test_a_member_of_staff_creates_a_category(client, session, staff_user):
    authorize(client, session, staff_user)

    res = client.post(CATEGORIES_URL, json={
        'name': 'Rust', 'title': 'Rust Dili', 'title_h1': 'Rust',
        'short_name': 'Rust',
    })

    assert res.status_code == 201
    assert res.json()['slug'] == 'rust'
    assert session.get(Category, res.json()['id']).name == 'Rust'


def test_a_signed_in_caller_may_rewrite_a_category(client, session, user):
    authorize(client, session, user)

    res = client.patch(detail_url(5), json={'title': 'Python Dili'})

    assert res.status_code == 200
    assert res.json()['title'] == 'Python Dili'


def test_a_taken_name_is_refused(client, session, staff_user):
    authorize(client, session, staff_user)

    res = client.post(CATEGORIES_URL, json={
        'name': 'Python', 'title': 'Yeni', 'title_h1': 'Yeni',
        'short_name': 'Yeni',
    })

    assert res.status_code == 400
    assert res.json() == {
        'name': ['Bu name alanına sahip category zaten mevcut.'],
    }


def test_a_category_slug_moves_forward(client, session, staff_user):
    authorize(client, session, staff_user)

    res = client.patch(detail_url('python'), json={'name': 'Python'})

    assert res.json()['slug'] == 'python-1'
