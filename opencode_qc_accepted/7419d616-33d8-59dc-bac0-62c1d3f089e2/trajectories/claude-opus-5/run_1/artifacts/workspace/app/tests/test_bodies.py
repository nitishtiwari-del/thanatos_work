"""How a mutating route reads and validates the body it is handed."""

from conftest import authorize

from app import settings

CREATE_USER_URL = '/api/user/create/'
TOKEN_URL = '/api/user/token/'


def test_an_empty_document_decodes_to_no_fields(client):
    res = client.post(CREATE_USER_URL, content=b'',
                      headers={'Content-Type': 'application/json'})

    assert res.status_code == 400
    assert res.json() == {'email': ['Bu alan zorunlu.'],
                          'password': ['Bu alan zorunlu.']}


def test_an_explicit_null_document_decodes_to_no_fields(client):
    res = client.post(CREATE_USER_URL, content=b'null',
                      headers={'Content-Type': 'application/json'})

    assert res.status_code == 400
    assert res.json() == {'email': ['Bu alan zorunlu.'],
                          'password': ['Bu alan zorunlu.']}


def test_a_document_that_is_not_a_mapping_names_what_arrived(client):
    res = client.post(CREATE_USER_URL, json=[1, 2])

    assert res.status_code == 400
    assert res.json() == {
        'non_field_errors': [
            'Geçersiz veri. Bir sözlük bekleniyor, ama var list.',
        ],
    }

    res = client.post(CREATE_USER_URL, json='merhaba')

    assert res.json() == {
        'non_field_errors': [
            'Geçersiz veri. Bir sözlük bekleniyor, ama var str.',
        ],
    }


def test_malformed_json_carries_the_message_of_the_decoder(client):
    res = client.post(CREATE_USER_URL, content=b'{',
                      headers={'Content-Type': 'application/json'})

    assert res.status_code == 400
    assert res.json()['detail'].startswith('JSON parse error - ')


def test_an_undeclared_body_is_read_as_a_form(client):
    res = client.post(TOKEN_URL, content=b'email=one&password=',
                      headers={'Content-Type': ''})

    assert res.status_code == 400
    assert res.json() == {'password': ['Bu alan boş bırakılmamalı.']}


def test_a_repeated_form_field_collapses_into_a_list(client, session, user):
    authorize(client, session, user)

    res = client.post('/api/recipe/articles/', data={
        'title': 'Yeni yazı',
        'title_h1': 'Yeni yazı',
        'categories': ['5', '6'],
    })

    assert res.status_code == 201
    assert res.json()['categories'] == [5, 6]


def test_an_unknown_media_type_is_refused(client):
    res = client.post(CREATE_USER_URL, content=b'merhaba',
                      headers={'Content-Type': 'text/plain'})

    assert res.status_code == 415
    assert res.json() == {
        'detail': 'İstekte desteklenmeyen medya tipi: "text/plain".',
    }


def test_a_null_is_checked_before_the_type_of_a_field(client):
    res = client.post(CREATE_USER_URL, json={'email': None,
                                             'password': None})

    assert res.status_code == 400
    assert res.json() == {'email': ['Bu alan boş bırakılmamalı.'],
                          'password': ['Bu alan boş bırakılmamalı.']}


def test_every_offending_field_is_reported_in_one_pass(client, session,
                                                       user):
    authorize(client, session, user)

    res = client.post('/api/recipe/comments/', json={
        'email': 'reader@pythontr.com', 'name': 'Reader',
    })

    assert res.status_code == 400
    assert list(res.json()) == ['ip', 'content_type', 'object_id']


def test_a_taken_value_is_reported_with_the_name_of_the_model(client,
                                                              session,
                                                              user):
    res = client.post(CREATE_USER_URL, json={
        'email': user.email, 'username': user.username,
        'password': '123qwe', 'confirm_password': '123qwe',
    })

    assert res.status_code == 400
    assert res.json() == {
        'email': ['Bu email alanına sahip user zaten mevcut.'],
        'username': ['Bu username alanına sahip user zaten mevcut.'],
    }


def test_an_uploaded_image_is_stored_and_published(client, session, user,
                                                   tmp_path, monkeypatch):
    monkeypatch.setattr(settings, 'BASE_DIR', str(tmp_path))
    authorize(client, session, user)
    png = (b'\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01'
           b'\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89')

    res = client.post('/api/recipe/articles/', data={
        'title': 'Resimli yazı', 'title_h1': 'Resimli yazı',
    }, files={'image': ('resim.png', png, 'image/png')})

    # The row moves what was uploaded into a folder of its own once it
    # knows the key it was written under.
    assert res.status_code == 201
    assert res.json()['image'] == \
        'http://testserver/static/article/1/resim.png'
    assert res.json()['image_url'] == '/static/article/1/resim.png'
    assert (tmp_path / 'static' / 'article' / '1' /
            'resim.png').read_bytes() == png


def test_an_image_sent_as_a_data_uri_is_stored(client, session, user,
                                               tmp_path, monkeypatch):
    monkeypatch.setattr(settings, 'BASE_DIR', str(tmp_path))
    authorize(client, session, user)

    res = client.post('/api/recipe/articles/', json={
        'title': 'Veri yazısı', 'title_h1': 'Veri yazısı',
        'image': 'data:image/png;base64,aGVsbG8=',
    })

    assert res.status_code == 201
    assert res.json()['image'].endswith('/static/article/1/veri-yazs.png')
    assert (tmp_path / 'static' / 'article' / '1' /
            'veri-yazs.png').read_bytes() == b'hello'
