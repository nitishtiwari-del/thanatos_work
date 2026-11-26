"""Mail helpers: :class:`EmailMessage`, connections and :data:`outbox`."""

from __future__ import annotations

from smtplib import SMTPException

from app import settings
from app.mail.backends.base import BaseEmailBackend
from app.mail.backends.console import EmailBackend as ConsoleEmailBackend
from app.mail.backends.locmem import EmailBackend as LocMemEmailBackend
from app.mail.backends.smtp import EmailBackend as SMTPEmailBackend

__all__ = [
    'BaseEmailBackend', 'ConsoleEmailBackend', 'EmailMessage',
    'EmailMultiAlternatives', 'LocMemEmailBackend', 'SMTPEmailBackend',
    'SMTPException', 'get_connection', 'send_mail', 'outbox',
]


class EmailMessage:
    """A container for a single outgoing mail message."""

    def __init__(self, subject='', body='', from_email=None, to=None,
                 bcc=None, connection=None, attachments=None, headers=None,
                 cc=None, reply_to=None):
        self.subject = subject
        self.body = body
        self.from_email = from_email or settings.DEFAULT_FROM_EMAIL
        if to:
            if isinstance(to, str):
                raise TypeError('"to" argument must be a list or tuple')
            self.to = list(to)
        else:
            self.to = []
        if cc:
            if isinstance(cc, str):
                raise TypeError('"cc" argument must be a list or tuple')
            self.cc = list(cc)
        else:
            self.cc = []
        if bcc:
            if isinstance(bcc, str):
                raise TypeError('"bcc" argument must be a list or tuple')
            self.bcc = list(bcc)
        else:
            self.bcc = []
        if reply_to:
            if isinstance(reply_to, str):
                raise TypeError('"reply_to" argument must be a list or tuple')
            self.reply_to = list(reply_to)
        else:
            self.reply_to = []
        self.attachments = attachments or []
        self.extra_headers = headers or {}
        self.connection = connection

    @property
    def recipients(self):
        """The addresses the message is delivered to."""
        return [address for address in (self.to + self.cc + self.bcc)
                if address]

    def send(self, fail_silently: bool = False) -> int:
        if not self.recipients:
            # Do not send an empty message.
            return 0
        connection = self.connection or get_connection()
        return connection.send_messages([self])

    def attach(self, *args):
        if len(args) == 1:
            self.attachments.append(args[0])
        elif len(args) == 2:
            self.attachments.append((args[0], args[1]))
        else:
            filename, content, mimetype = args
            self.attachments.append((filename, content, mimetype))

    def attach_file(self, path, mimetype=None):
        self.attachments.append((path, None, mimetype))


class EmailMultiAlternatives(EmailMessage):
    """A message with alternative content types, all delivered together."""

    def __init__(self, subject='', body='', from_email=None, to=None,
                 bcc=None, connection=None, attachments=None, headers=None,
                 alternatives=None, cc=None, reply_to=None):
        super().__init__(subject, body, from_email, to, bcc, connection,
                         attachments, headers, cc, reply_to)
        self.alternatives = alternatives or []

    def attach_alternative(self, content, mimetype):
        self.alternatives.append((content, mimetype))


def get_connection(backend: str = None, fail_silently: bool = False,
                   **kwargs) -> BaseEmailBackend:
    """Load the configured mail backend, or the one named by ``backend``."""
    path = backend or settings.EMAIL_BACKEND
    module_name, _, class_name = path.rpartition('.')
    if not module_name:
        raise ValueError(
            'The email backend path %r is not a dotted path.' % path)
    module = __import__(module_name, fromlist=[class_name])
    backend_class = getattr(module, class_name)
    return backend_class(fail_silently=fail_silently, **kwargs)


def send_mail(subject, message, from_email, recipient_list,
              fail_silently: bool = False, **kwargs) -> int:
    """Deliver a single message and return the number of mails delivered."""
    connection = kwargs.pop('connection', None) or get_connection()
    mail = EmailMessage(subject, message, from_email, recipient_list,
                        connection=connection)
    try:
        count = connection.send_messages([mail])
    except Exception:
        if fail_silently:
            return 0
        raise
    return count if count is not None else 0


# The messages collected by the locmem backend, in delivery order.
outbox = LocMemEmailBackend.outbox
