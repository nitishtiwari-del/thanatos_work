"""The messages of the recipe API."""

from conftest import authorize, make_message, make_user

MESSAGES_URL = '/api/recipe/messages/'


def detail_url(key):
    return f'{MESSAGES_URL}{key}/'


def test_every_route_needs_an_identity(client):
    assert client.get(MESSAGES_URL).status_code == 401
    assert client.post(MESSAGES_URL, json={}).status_code == 401


def test_a_conversation_is_visible_to_both_parties(client, session, user,
                                                   other_user):
    make_message(session, other_user, user, subject='Sana')
    make_message(session, user, other_user, subject='Ondan')
    stranger = make_user(session, 'stranger@pythontr.com',
                         username='stranger')
    outsider = make_user(session, 'outsider@pythontr.com',
                         username='outsider')
    make_message(session, stranger, outsider, subject='Başkaları')

    authorize(client, session, user)
    document = client.get(MESSAGES_URL).json()

    assert [row['subject'] for row in document['results']] == ['Ondan',
                                                               'Sana']
    assert list(document['results'][0]) == [
        'id', 'created_at', 'sender', 'user', 'subject', 'content', 'ip',
        'is_read', 'is_delete',
    ]


def test_the_inbox_and_the_outbox(client, session, user, other_user):
    make_message(session, other_user, user, subject='Gelen')
    make_message(session, user, other_user, subject='Giden')
    authorize(client, session, user)

    inbox = client.get(f'{MESSAGES_URL}?inbox=1').json()['results']
    outbox = client.get(f'{MESSAGES_URL}?outbox=1').json()['results']

    assert [row['subject'] for row in inbox] == ['Gelen']
    assert [row['subject'] for row in outbox] == ['Giden']


def test_a_deleted_message_is_invisible(client, session, user, other_user):
    make_message(session, other_user, user, subject='Silinmiş',
                 is_delete=True)
    make_message(session, other_user, user, subject='Gizlenmemiş',
                 is_sender_delete=True)
    authorize(client, session, user)

    results = client.get(MESSAGES_URL).json()['results']

    assert [row['subject'] for row in results] == ['Gizlenmemiş']


def test_the_search_narrows_on_the_subject(client, session, user,
                                           other_user):
    make_message(session, other_user, user, subject='Merhaba')
    make_message(session, other_user, user, subject='Günaydın')
    authorize(client, session, user)

    results = client.get(f'{MESSAGES_URL}?search=merh').json()['results']

    assert [row['subject'] for row in results] == ['Merhaba']


def test_a_message_outside_the_conversation_is_not_found(client, session,
                                                         user):
    stranger = make_user(session, 'stranger@pythontr.com',
                         username='stranger')
    outsider = make_user(session, 'outsider@pythontr.com',
                         username='outsider')
    message = make_message(session, stranger, outsider)
    authorize(client, session, user)

    res = client.get(detail_url(message.id))

    assert res.status_code == 404
    assert res.json() == {
        'detail': 'No Message matches the given query.',
    }


def test_delete_is_not_allowed(client, session, user, other_user):
    message = make_message(session, other_user, user)
    authorize(client, session, user)

    res = client.delete(detail_url(message.id))

    assert res.status_code == 405
    assert res.headers['allow'] == 'GET, PUT, PATCH, HEAD, OPTIONS'


def test_a_new_message_is_sent_by_the_caller(client, session, user,
                                             other_user):
    authorize(client, session, user)

    res = client.post(MESSAGES_URL, json={
        'sender': user.id, 'user': other_user.id, 'subject': 'Merhaba',
        'content': 'Nasılsın?', 'ip': '127.0.0.1',
    })

    assert res.status_code == 201
    assert res.json()['sender'] == user.id
