"""The verbs each route advertises."""

import pytest

from conftest import authorize, make_article, make_slider

ADVERTISED = [
    ('/api/recipe/', 'GET, HEAD, OPTIONS'),
    ('/api/user/admin/', 'GET, HEAD, OPTIONS'),
    ('/api/recipe/categories/', 'GET, POST, HEAD, OPTIONS'),
    ('/api/recipe/articles/', 'GET, POST, HEAD, OPTIONS'),
    ('/api/recipe/sliders/', 'GET, POST, HEAD, OPTIONS'),
    ('/api/recipe/comments/', 'GET, POST, HEAD, OPTIONS'),
    ('/api/recipe/messages/', 'GET, POST, HEAD, OPTIONS'),
    ('/api/recipe/categories/5/', 'GET, PUT, PATCH, HEAD, OPTIONS'),
    ('/api/recipe/sliders/1/', 'GET, PUT, PATCH, HEAD, OPTIONS'),
    ('/api/recipe/comments/1/', 'GET, PUT, PATCH, HEAD, OPTIONS'),
    ('/api/recipe/messages/1/', 'GET, PUT, PATCH, HEAD, OPTIONS'),
    ('/api/recipe/articles/1/', 'GET, PUT, PATCH, DELETE, HEAD, OPTIONS'),
    ('/api/user/create/', 'POST, OPTIONS'),
    ('/api/user/token/', 'POST, OPTIONS'),
    ('/api/user/resend-activation/', 'POST, OPTIONS'),
    ('/api/user/reset-password/', 'POST, OPTIONS'),
    ('/api/user/me/', 'GET, PUT, PATCH, HEAD, OPTIONS'),
    ('/api/user/activate/0d1b7a4c-0000-4000-8000-000000000000/',
     'GET, HEAD, OPTIONS'),
    ('/api/user/reset-password/confirm/MQ/token/',
     'GET, POST, HEAD, OPTIONS'),
    ('/api/user/admin/users/', 'GET'),
    ('/api/user/admin/users/1/', 'GET, PATCH, DELETE'),
    ('/api/user/admin/page-visits/', 'GET, POST, HEAD, OPTIONS'),
    ('/api/user/admin/page-visits/1/',
     'GET, PUT, PATCH, DELETE, HEAD, OPTIONS'),
    ('/api/user/admin/page-visits/track_page_visit/', 'POST, OPTIONS'),
    ('/api/user/admin/page-visits/visitor_statistics/',
     'GET, HEAD, OPTIONS'),
    ('/api/user/admin/page-visits/referrer_analysis/', 'GET, HEAD, OPTIONS'),
]

#: A route that raises answers with the technical page, which carries no
#: Allow of its own, so it is asked what it advertises instead.
ASKED = [
    ('/api/user/admin/page-visits/content_performance/',
     'GET, HEAD, OPTIONS'),
]


@pytest.mark.parametrize('path,allow', ADVERTISED)
def test_what_a_route_advertises(client, session, user, path, allow):
    make_article(session, 'Bir yazı', is_active=True)
    make_slider(session, 'Bir afiş')
    authorize(client, session, user)

    assert client.get(path).headers['allow'] == allow


@pytest.mark.parametrize('path,allow', ASKED)
def test_what_a_route_that_raises_advertises(client, session, user, path,
                                             allow):
    authorize(client, session, user)

    assert client.options(path).headers['allow'] == allow
