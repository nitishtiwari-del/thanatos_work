"""Sending the email of the site."""
from email.message import Message
from email.utils import formatdate, make_msgid

from app.mail.backends.base import BaseEmailBackend  # noqa: F401
from app.mail.backends.console import ConsoleEmailBackend  # noqa: F401
from app.mail.backends.dummy import DummyEmailBackend  # noqa: F401
from app.mail.backends.locmem import LocmemEmailBackend  # noqa: F401
from app.mail.backends.smtp import SMTPEmailBackend  # noqa: F401

#: The short names of the mail backends and the paths they spell.
BACKENDS = {
    'smtp': 'app.mail.backends.smtp.SMTPEmailBackend',
    'console': 'app.mail.backends.console.ConsoleEmailBackend',
    'locmem': 'app.mail.backends.locmem.LocmemEmailBackend',
    'dummy': 'app.mail.backends.dummy.DummyEmailBackend',
    'django.core.mail.backends.smtp.EmailBackend':
        'app.mail.backends.smtp.SMTPEmailBackend',
    'django.core.mail.backends.console.EmailBackend':
        'app.mail.backends.console.ConsoleEmailBackend',
    'django.core.mail.backends.locmem.EmailBackend':
        'app.mail.backends.locmem.LocmemEmailBackend',
    'django.core.mail.backends.dummy.EmailBackend':
        'app.mail.backends.dummy.DummyEmailBackend',
    'app.custom_email_backend.CustomEmailBackend':
        'app.custom_email_backend.CustomEmailBackend',
}

DEFAULT_CHARSET = 'utf-8'


class EmailMessage:
    """A single email the site sends."""

    content_subtype = 'plain'

    def __init__(self, subject='', body='', from_email=None, to=None,
                 connection=None):
        self.subject = subject
        self.body = body
        self.from_email = from_email
        self.to = list(to) if to else []
        self.extra_headers = {}
        self.connection = connection

    def recipients(self):
        """Return every address the email is sent to."""
        return list(self.to)

    def encoded_subject(self, encoding):
        """Return the subject of the email, encoded when it is not ASCII."""
        from email.header import Header

        try:
            self.subject.encode('ascii')
            return self.subject
        except UnicodeEncodeError:
            return Header(self.subject, encoding).encode()

    def message(self):
        """Return the email as an RFC 2822 message."""
        encoding = DEFAULT_CHARSET

        msg = Message()
        msg.set_payload(self.body)
        msg['Content-Type'] = 'text/{}; charset="{}"'.format(
            self.content_subtype, encoding)
        msg['MIME-Version'] = '1.0'
        msg['Subject'] = self.encoded_subject(encoding)
        msg['From'] = self.extra_headers.get('From', self.from_email)
        msg['To'] = ', '.join(self.recipients())
        msg['Date'] = formatdate(localtime=False, usegmt=True)
        msg['Message-ID'] = make_msgid()
        for header, value in self.extra_headers.items():
            if header in ('From', 'To', 'Subject', 'Date', 'Message-ID'):
                continue
            msg[header] = value
        return msg

    def send(self, fail_silently=False):
        """Send the email, returning the number of its recipients."""
        if not self.recipients():
            return 0

        connection = self.connection or get_connection(fail_silently=fail_silently)
        return connection.send_messages([self])


def get_connection(backend=None, fail_silently=False, **kwargs):
    """Return the mail backend the configuration names."""
    from flask import current_app

    if backend is None:
        try:
            backend = current_app.config.get(
                'MAIL_BACKEND', 'app.mail.backends.smtp.SMTPEmailBackend')
        except RuntimeError:
            backend = 'app.mail.backends.smtp.SMTPEmailBackend'

    backend = BACKENDS.get(backend, backend)
    if isinstance(backend, str):
        from app.mail.utils import import_string

        backend = import_string(backend)

    return backend(fail_silently=fail_silently, **kwargs)


def send_mail(subject, message, from_email, recipient_list,
              fail_silently=False, connection=None):
    """Send a single email, returning the number of its recipients."""
    email = EmailMessage(subject, message, from_email, recipient_list,
                         connection=connection)
    return email.send(fail_silently=fail_silently)


def send_messages(messages, fail_silently=False):
    """Send every email of a list through a single connection."""
    if not messages:
        return 0
    connection = get_connection(fail_silently=fail_silently)
    return connection.send_messages(list(messages))
