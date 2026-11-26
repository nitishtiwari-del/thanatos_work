"""The message model, the way the recipe routes rely on it."""

from sqlalchemy import or_

from core.models import Message, User


def make_user(database, email='test@hotmail.com', password='123qwe'):
    return User.objects.create_user(
        database, email=email, password=password,
        username=email.split('@')[0])


class TestMessageModel:

    def test_message_str(self, database):
        user = make_user(database, email='user@hotmail.com')
        sender = make_user(database, email='sender@hotmail.com')
        message = Message(
            sender_id=sender.pk,
            user_id=user.pk,
            subject='Hello',
            content='I want to meet you! Plase.',
            ip='127.0.0.1',
        ).save(database)

        assert str(message) == message.subject

    def test_message_delete(self, database):
        user = make_user(database, email='user@hotmail.com')
        sender = make_user(database, email='sender@hotmail.com')
        message = Message(
            sender_id=sender.pk,
            user_id=user.pk,
            subject='Hello',
            content='I want to meet you! Plase.',
            ip='127.0.0.1',
        ).save(database)

        message.is_delete = True
        message.save(database)
        visible = database.query(Message).filter(
            Message.is_delete.is_(False), Message.id == message.pk).all()
        assert visible == []

        message.is_delete = False
        message.save(database)
        visible = database.query(Message).filter(
            Message.is_delete.is_(False), Message.id == message.pk).all()
        assert [row.pk for row in visible] == [message.pk]

    def test_get_user_inbox_and_outbox(self, database):
        user = make_user(database, email='getlist@gmail.com')
        sender = make_user(database, email='test@msn.com')
        for author, recipient in ((sender, user), (user, sender),
                                  (sender, user), (user, sender)):
            Message(
                sender_id=author.pk, user_id=recipient.pk,
                subject='Hello', content='Probe', ip='127.0.0.1',
            ).save(database)

        messages = database.query(Message).filter(or_(
            Message.user_id == user.pk, Message.sender_id == user.pk,
        )).order_by(Message.id).all()

        assert len(messages) == 4

    def test_get_user_inbox(self, database):
        user = make_user(database, email='getlistin@gmail.com')
        sender = make_user(database, email='testin@msn.com')
        for author, recipient in ((sender, user), (user, sender),
                                  (sender, user), (user, sender)):
            Message(
                sender_id=author.pk, user_id=recipient.pk,
                subject='Hello', content='Probe', ip='127.0.0.1',
            ).save(database)
        deleted = database.query(Message).filter(
            Message.user_id == user.pk).order_by(Message.id).first()
        deleted.is_delete = True
        deleted.save(database)

        messages = database.query(Message).filter(
            Message.user_id == user.pk, Message.is_delete.is_(False),
        ).order_by(Message.id).all()

        assert len(messages) == 1

    def test_get_user_outbox(self, database):
        user = make_user(database, email='getlistout@gmail.com')
        sender = make_user(database, email='testout@msn.com')
        for author, recipient in ((sender, user), (user, sender),
                                  (sender, user), (user, sender)):
            Message(
                sender_id=author.pk, user_id=recipient.pk,
                subject='Hello', content='Probe', ip='127.0.0.1',
            ).save(database)
        deleted = database.query(Message).filter(
            Message.user_id == user.pk).order_by(Message.id).first()
        deleted.is_delete = True
        deleted.save(database)

        messages = database.query(Message).filter(
            Message.sender_id == user.pk, Message.is_delete.is_(False),
        ).order_by(Message.id).all()

        assert len(messages) == 2
