"""Sending mail."""

import io

import app.mail
from app import settings
from app.custom_email_backend import CustomEmailBackend
from app.mail import EmailMessage, get_connection, send_mail
from app.mail.backends.base import BaseEmailBackend
from app.mail.backends.console import EmailBackend as ConsoleBackend
from app.mail.backends.locmem import EmailBackend as LocmemBackend
from app.mail.backends.smtp import EmailBackend as SMTPBackend


def test_the_configured_backend_is_resolved_from_its_path():
    assert isinstance(get_connection(), LocmemBackend)
    assert isinstance(
        get_connection('app.mail.backends.console.EmailBackend'),
        ConsoleBackend)
    assert isinstance(get_connection(settings.EMAIL_BACKEND),
                      BaseEmailBackend)


def test_the_recipients_of_a_message_are_a_property():
    message = EmailMessage('Konu', 'Gövde', 'from@pythontr.com',
                           ['to@pythontr.com'], cc=['cc@pythontr.com'],
                           bcc=['bcc@pythontr.com'])

    assert message.recipients == ['to@pythontr.com', 'cc@pythontr.com',
                                  'bcc@pythontr.com']


def test_the_locmem_backend_collects_what_it_is_handed():
    app.mail.outbox.clear()

    sent = send_mail('Konu', 'Gövde', 'from@pythontr.com',
                     ['to@pythontr.com'])

    assert sent == 1
    assert len(app.mail.outbox) == 1
    assert app.mail.outbox[0].subject == 'Konu'
    app.mail.outbox.clear()


def test_the_console_backend_reads_the_recipients():
    written = io.StringIO()

    sent = send_mail('Konu', 'Gövde', 'from@pythontr.com',
                     ['to@pythontr.com'],
                     connection=ConsoleBackend(stream=written))

    assert sent == 1
    assert 'Konu' in written.getvalue()


def test_a_message_without_a_recipient_goes_nowhere():
    assert EmailMessage('Konu', 'Gövde', 'from@pythontr.com', []).send() == 0


def test_the_base_backend_leaves_the_delivery_to_its_subclasses():
    try:
        BaseEmailBackend().send_messages([])
    except NotImplementedError:
        pass
    else:
        raise AssertionError('the base backend delivered a message')


def test_the_deployed_backend_asks_no_questions_of_the_certificate():
    backend = CustomEmailBackend(host='localhost', port=25,
                                 fail_silently=True)

    assert isinstance(backend, SMTPBackend)
    assert backend.open() is False or backend.connection is None
