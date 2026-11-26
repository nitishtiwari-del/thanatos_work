"""The tests of the model of the messages."""
from app.api.test import TestCase
from core.lookups import Q
from core.models import Message, get_user_model


def make_user(email='test@hotmail.com', password='123qwe'):
    return get_user_model().objects.create_user(email, password)


class ModelTests(TestCase):
    """The messages the users of the site send each other."""

    def test_message_str(self):
        user = make_user('user@hotmail.com')
        sender = make_user('sender@hotmail.com')
        message = Message.objects.create(
            sender=sender,
            user=user,
            subject='Hello',
            content='I want to meet you! Plase.',
            ip='127.0.0.1',
        )

        self.assertEqual(str(message), message.subject)

    def test_message_delete(self):
        user = make_user('user@hotmail.com')
        sender = make_user('sender@hotmail.com')
        message = Message.objects.create(
            sender=sender,
            user=user,
            subject='Hello',
            content='I want to meet you! Plase.',
            ip='127.0.0.1',
        )

        message.is_delete = True
        message.save()

        self.assertIsNone(Message.objects.filter(id=message.id).last())

        message.is_delete = False
        message.save()

        self.assertFalse(Message.objects.filter(id=message.id).last().is_delete)

    def test_get_user_inbox_and_autbox(self):
        user = make_user('getlist@gmail.com')
        sender = make_user('test@msn.com')
        for subject, content in (
                ('Hello', 'I wanna ask a question about your apache content'),
                ('re:Hello', 'Of course, what is the problem, how can I help you?'),
                ('Re:Hello', 'Thank you for your answer bla.. bla..'),
                ('re:Hello', '....sure...')):
            Message.objects.create(
                sender=sender if subject == 'Hello' else user,
                user=user if subject == 'Hello' else sender,
                subject=subject,
                content=content,
                ip='127.0.0.1',
            )

        messages = Message.objects.filter(
            Q(user=user) | Q(sender=user),
        ).order_by('id')

        self.assertEqual(messages.count(), 4)

    def test_get_user_inbox(self):
        user = make_user('getlistin@gmail.com')
        sender = make_user('testin@msn.com')
        Message.objects.create(
            sender=sender,
            user=user,
            subject='Hello',
            content='I wanna ask a question about your apache content',
            ip='127.0.0.1',
        )
        Message.objects.create(
            sender=user,
            user=sender,
            subject='re:Hello',
            content='Of course, what is the problem, how can I help you?',
            ip='127.0.0.1',
        )
        deleted = Message.objects.create(
            sender=sender,
            user=user,
            subject='Re:Hello',
            content='Thank you for your answer bla.. bla..',
            ip='127.0.0.1',
        )
        Message.objects.create(
            sender=user,
            user=sender,
            subject='re:Hello',
            content='....sure...',
            ip='127.0.0.1',
        )

        deleted.is_delete = True
        deleted.save()

        self.assertEqual(Message.objects.filter(user=user).order_by('id').count(), 1)

    def test_get_user_outbox(self):
        user = make_user('getlistout@gmail.com')
        sender = make_user('testout@msn.com')
        Message.objects.create(
            sender=sender,
            user=user,
            subject='Hello',
            content='I wanna ask a question about your apache content',
            ip='127.0.0.1',
        )
        Message.objects.create(
            sender=user,
            user=sender,
            subject='re:Hello',
            content='Of course, what is the problem, how can I help you?',
            ip='127.0.0.1',
        )

        self.assertEqual(Message.objects.filter(sender=user).order_by('id').count(), 1)
