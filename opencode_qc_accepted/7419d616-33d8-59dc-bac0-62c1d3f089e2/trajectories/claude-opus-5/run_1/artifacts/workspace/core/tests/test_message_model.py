"""The messages."""

from conftest import make_message

from core.models import Message


def test_a_message_knows_both_of_its_parties(session, user, other_user):
    message = make_message(session, other_user, user, subject='Merhaba')

    assert message.sender_id == other_user.id
    assert message.user_id == user.id
    assert message.is_read is False
    assert message.is_delete is False
    assert message.is_sender_delete is False
    assert str(message) == 'Merhaba'


def test_a_message_is_read_back_by_its_key(session, user, other_user):
    message = make_message(session, other_user, user)

    assert session.get(Message, message.pk) is message
