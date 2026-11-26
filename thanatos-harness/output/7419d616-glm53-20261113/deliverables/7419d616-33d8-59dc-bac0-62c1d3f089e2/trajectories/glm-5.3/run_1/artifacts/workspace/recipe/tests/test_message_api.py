"""The message routes, driven the way a client drives them."""

import pytest

from core.models import Message, User

MESSAGES_URL = '/api/recipe/messages/'
MESSAGES_INBOX_URL = MESSAGES_URL + '?inbox=true'
MESSAGES_OUTBOX_URL = MESSAGES_URL + '?outbox=true'


def detail_url(pk):
    """The detail address of one message."""
    return MESSAGES_URL + '%s/' % pk


class TestPublicMessageApi:
    """The message routes, reached without credentials."""

    @pytest.fixture
    def accounts(self, log_in):
        _response, recipient, _key = log_in(email='test1@hotmail.com',
                                            password='123qwe')
        _response, sender, _key = log_in(email='test2@hotmail.com',
                                         password='123qwe')
        return recipient, sender

    def test_list_message_login_required(self, client):
        response = client.get(MESSAGES_URL)

        assert response.status_code == 401

    def test_dont_create_message(self, client, accounts):
        _recipient, sender = accounts
        message = {
            'sender': sender.pk,
            'user': sender.pk,
            'subjet': 'This is a test',
            'content': 'Hello, How are you!',
            'ip': '127.0.0.1',
        }
        response = client.post(MESSAGES_URL, json=message)

        assert response.status_code == 401


class TestPrivateMessageApi:
    """The message routes, reached with credentials."""

    @pytest.fixture
    def accounts(self, log_in):
        _response, recipient, key = log_in(email='test12@hotmail.com',
                                           password='123qwe')
        _response, sender, _key = log_in(email='test13@hotmail.com',
                                         password='123qwe')
        return recipient, key, sender

    @pytest.fixture
    def speak(self, client, accounts):
        _recipient, key, _sender = accounts

        def speak(method, url, **payload):
            return client.request(method, url, json=payload or None, headers={
                'Authorization': 'Token %s' % key,
            })
        return speak

    def test_create_message(self, client, accounts):
        recipient, _key, sender = accounts
        message = {
            'sender': sender.pk,
            'user': recipient.pk,
            'subject': 'This is a test',
            'content': 'Hello, How are you!',
            'ip': '127.0.0.1',
        }

        response = client.post(MESSAGES_URL, json=message, headers={
            'Authorization': 'Token %s' % accounts[1],
        })

        assert response.status_code == 201

    def test_dont_delete_message(self, client, database, accounts):
        recipient, key, sender = accounts
        message = Message(
            sender_id=sender.pk,
            user_id=recipient.pk,
            subject='Hello,',
            content='How are you!',
            ip='127.0.0.1',
        ).save(database)
        database.commit()

        response = client.delete(detail_url(message.pk), headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 405

    def test_get_all_messages(self, client, database, accounts):
        recipient, key, sender = accounts
        Message(
            sender_id=sender.pk, user_id=recipient.pk, subject='Hello,',
            content='How are you!', ip='127.0.0.1',
        ).save(database)
        Message(
            sender_id=recipient.pk, user_id=sender.pk, subject='re:Hello,',
            content='Thank you and you!', ip='127.0.0.1',
        ).save(database)

        other_sender = User.objects.create_user(
            database, email='test222@hotmail.com',
            password='123qwe', username='test222', is_active=True)
        other_user = User.objects.create_user(
            database, email='test223@hotmail.com',
            password='123qwe', username='test223', is_active=True)

        Message(
            sender_id=other_sender.pk, user_id=other_user.pk,
            subject='re:Hello,', content='Thank you and you!',
            ip='127.0.0.1',
        ).save(database)
        database.commit()

        response = client.get(MESSAGES_URL, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200
        assert len(response.json()['results']) == 2

    def test_get_inbox_messages(self, client, database, accounts):
        recipient, key, sender = accounts
        Message(
            sender_id=sender.pk, user_id=recipient.pk, subject='Hello,',
            content='How are you!', ip='127.0.0.1',
        ).save(database)
        Message(
            sender_id=sender.pk, user_id=recipient.pk, subject='re:Hello,',
            content='Thank you and you!', ip='127.0.0.1', is_delete=True,
        ).save(database)

        other_sender = User.objects.create_user(
            database, email='test222@hotmail.com',
            password='123qwe', username='test222', is_active=True)
        other_user = User.objects.create_user(
            database, email='test223@hotmail.com',
            password='123qwe', username='test223', is_active=True)

        Message(
            sender_id=other_sender.pk, user_id=other_user.pk,
            subject='re:Hello,', content='Thank you and you!',
            ip='127.0.0.1',
        ).save(database)
        database.commit()

        response = client.get(MESSAGES_INBOX_URL, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200
        assert len(response.json()['results']) == 1

    def test_get_outbox_messages(self, client, database, accounts):
        recipient, key, sender = accounts
        Message(
            sender_id=sender.pk, user_id=recipient.pk, subject='Hello,',
            content='How are you!', ip='127.0.0.1',
        ).save(database)
        Message(
            sender_id=recipient.pk, user_id=sender.pk, subject='re:Hello,',
            content='Thank you and you!', ip='127.0.0.1',
        ).save(database)

        other_user = User.objects.create_user(
            database, email='test223@hotmail.com',
            password='123qwe', username='test223', is_active=True)

        Message(
            sender_id=recipient.pk, user_id=other_user.pk,
            subject='re:Hello,', content='Thank you and you!',
            ip='127.0.0.1',
        ).save(database)
        database.commit()

        response = client.get(MESSAGES_OUTBOX_URL, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200
        assert len(response.json()['results']) == 2

    def test_get_single_messages(self, client, database, accounts):
        recipient, key, sender = accounts
        Message(
            sender_id=sender.pk, user_id=recipient.pk, subject='Hello,',
            content='How are you!', ip='127.0.0.1',
        ).save(database)
        message = Message(
            sender_id=sender.pk, user_id=recipient.pk, subject='Hello 2,',
            content='How are you!', ip='127.0.0.1',
        ).save(database)
        database.commit()

        response = client.get(detail_url(message.pk), headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 200

    def test_the_caller_is_the_recipient_of_a_new_message(
            self, client, database, accounts):
        """The row the caller writes is addressed to them, not the payload."""
        recipient, key, sender = accounts

        response = client.post(MESSAGES_URL, json={
            'sender': sender.pk,
            'user': sender.pk,
            'subject': 'This is a test',
            'content': 'Hello, How are you!',
            'ip': '127.0.0.1',
        }, headers={'Authorization': 'Token %s' % key})
        database.expire_all()

        assert response.status_code == 201
        assert response.json()['user'] == recipient.pk
        assert response.json()['sender'] == sender.pk

    def test_a_message_without_a_sender_keeps_none(
            self, client, database, accounts):
        recipient, key, _sender = accounts

        response = client.post(MESSAGES_URL, json={
            'user': recipient.pk,
            'subject': 'This is a test',
            'content': 'Hello, How are you!',
            'ip': '127.0.0.1',
        }, headers={'Authorization': 'Token %s' % key})

        assert response.status_code == 201
        assert response.json()['sender'] is None
