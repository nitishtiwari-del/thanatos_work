"""The tests of the email the site sends."""
from app.api.test import TestCase
from app.mail import EmailMessage, get_connection, send_mail
from app.mail.backends.console import ConsoleEmailBackend
from app.mail.backends.dummy import DummyEmailBackend
from app.mail.backends.locmem import LocmemEmailBackend, outbox
from app.mail.backends.smtp import SMTPEmailBackend


class EmailMessageTests(TestCase):
    """The email the site sends."""

    def setUp(self):
        del outbox[:]

    def test_the_message_carries_one_header_of_each(self):
        message = EmailMessage(
            subject='Konu',
            body='Selam',
            from_email='a@b.com',
            to=['x@y.com', 'z@w.com'],
        )
        raw = message.message().as_string()

        self.assertEqual(raw.count('Subject: Konu'), 1)
        self.assertIn('From: a@b.com', raw)
        self.assertIn('To: x@y.com, z@w.com', raw)
        self.assertIn('Date:', raw)
        self.assertIn('Message-ID: <', raw)
        self.assertIn('Content-Type: text/plain; charset="utf-8"', raw)
        self.assertEqual(message.message().get_payload(), 'Selam')

    def test_a_non_ascii_subject_stays_seven_bit(self):
        message = EmailMessage(subject='Konu Türkçe', body='Selam',
                                from_email='a@b.com', to=['x@y.com'])
        self.assertEqual(message.message()['Subject'], '=?utf-8?b?S29udSBUw7xya8OnZQ==?=')

    def test_the_headers_of_the_sender_replace_the_from(self):
        message = EmailMessage('Konu', 'Selam', 'a@b.com', ['x@y.com'])
        message.extra_headers['From'] = 'other@b.com'
        message.extra_headers['To'] = 'ignored@b.com'

        self.assertIn('From: other@b.com', message.message().as_string())
        self.assertNotIn('ignored@b.com', message.message().as_string())

    def test_a_message_without_a_recipient_is_not_sent(self):
        self.assertEqual(
            EmailMessage('Konu', 'Selam', 'a@b.com').send(fail_silently=True), 0)

    def test_the_backends_are_resolved_by_name(self):
        self.assertIsInstance(get_connection('locmem'), LocmemEmailBackend)
        self.assertIsInstance(get_connection('console'), ConsoleEmailBackend)
        self.assertIsInstance(get_connection('dummy'), DummyEmailBackend)
        self.assertIsInstance(get_connection('smtp'), SMTPEmailBackend)
        self.assertIsInstance(
            get_connection('django.core.mail.backends.locmem.EmailBackend'),
            LocmemEmailBackend)
        self.assertIsInstance(
            get_connection('app.custom_email_backend.CustomEmailBackend'),
            get_connection('app.mail.backends.smtp.SMTPEmailBackend').__class__.__mro__[0]
            and __import__('app.custom_email_backend', fromlist=['CustomEmailBackend']).CustomEmailBackend)

    def test_the_locmem_backend_collects_its_messages(self):
        send_mail('Konu', 'Selam', 'a@b.com', ['x@y.com'],
                  fail_silently=False, connection=get_connection('locmem'))

        self.assertEqual(len(outbox), 1)
        self.assertEqual(outbox[0].subject, 'Konu')

    def test_the_console_backend_writes_its_messages(self):
        import io

        stream = io.StringIO()
        backend = ConsoleEmailBackend(stream=stream)
        count = backend.send_messages([EmailMessage('Konu', 'Selam', 'a@b.com',
                                                    ['x@y.com'])])

        self.assertEqual(count, 1)
        self.assertIn('Subject: Konu', stream.getvalue())
        self.assertIn('-' * 79, stream.getvalue())

    def test_the_dummy_backend_counts_its_messages(self):
        backend = DummyEmailBackend()
        count = backend.send_messages([EmailMessage('Konu', 'Selam', 'a@b.com',
                                                    ['x@y.com'])])

        self.assertEqual(count, 1)
        self.assertEqual(backend.count, 1)

    def test_the_smtp_backend_keeps_its_connection(self):
        class Failing:
            def __init__(self, host, port, timeout=None):
                raise OSError('unreachable')

        backend = SMTPEmailBackend(host='localhost', port=1,
                                    fail_silently=True, connection_class=Failing)
        self.assertFalse(backend.open())
        self.assertEqual(backend.send_messages(
            [EmailMessage('Konu', 'Selam', 'a@b.com', ['x@y.com'])]), 0)
