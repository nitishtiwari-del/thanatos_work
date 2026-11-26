"""The request pipeline around a route."""

SECURITY_HEADERS = {
    'x-content-type-options': 'nosniff',
    'referrer-policy': 'same-origin',
    'cross-origin-opener-policy': 'same-origin',
}


def test_every_response_carries_the_security_headers(client):
    for path in ['/api/recipe/categories/', '/api/nowhere/', '/api/recipe']:
        headers = client.get(path).headers
        for name, value in SECURITY_HEADERS.items():
            assert headers[name] == value


def test_a_routed_response_names_its_language_and_frames(client):
    headers = client.get('/api/recipe/categories/').headers

    assert headers['x-frame-options'] == 'DENY'
    assert headers['content-language'] == 'tr'
    assert headers['vary'] == 'Accept, Accept-Language'


def test_a_bare_not_found_varies_on_the_language_alone(client):
    headers = client.get('/api/nowhere/').headers

    assert headers['vary'] == 'Accept-Language'
    assert headers['content-language'] == 'tr'


def test_a_host_this_site_does_not_answer_as_is_refused(client):
    res = client.get('/api/recipe/categories/',
                     headers={'Host': 'elsewhere.example'})

    assert res.status_code == 400
    assert res.headers['content-type'].startswith('text/html')
    for name, value in SECURITY_HEADERS.items():
        assert res.headers[name] == value
    assert 'x-frame-options' not in res.headers
    assert 'content-language' not in res.headers
    assert 'vary' not in res.headers


def test_a_missing_slash_is_pointed_at_the_slashed_path(client):
    res = client.get('/api/recipe/categories?search=py&page=1')

    assert res.status_code == 301
    assert res.headers['location'] == \
        '/api/recipe/categories/?search=py&page=1'
    assert 'x-frame-options' not in res.headers
    assert 'content-language' not in res.headers
    assert 'allow' not in res.headers


def test_a_path_that_resolves_is_left_alone(client):
    assert client.get('/api/recipe/categories.json').status_code == 200
    assert client.get('/api/nowhere').status_code == 404


def test_a_double_slash_renders_the_technical_page(client):
    res = client.get('//')

    assert res.status_code == 404
    assert res.headers['content-type'] == 'text/html; charset=utf-8'


def test_a_route_that_raises_renders_the_technical_page(client):
    res = client.get('/api/recipe/articles/4242/')

    assert res.status_code == 500
    assert res.headers['content-type'] == 'text/html; charset=utf-8'
    assert res.headers['x-content-type-options'] == 'nosniff'


def test_no_cross_origin_header_is_emitted(client):
    res = client.get('/api/recipe/categories/',
                     headers={'Origin': 'https://pythontr.com'})

    assert not [name for name in res.headers
                if name.startswith('access-control-')]
