"""Sending mail.

``get_connection`` resolves the dotted path in ``settings.EMAIL_BACKEND``, and
the locmem backend collects what it is handed in :data:`outbox`.
"""

from email.message import EmailMessage as MIMEMessage
from email.utils import formatdate, make_msgid
from typing import Any, Iterable, Sequence

from app import settings
from app.utils import import_string


#: The messages the locmem backend was handed.
outbox: list['EmailMessage'] = []


class EmailMessage:
    """A mail about to be sent."""

    content_subtype = 'plain'

    def __init__(self, subject: str = '', body: str = '',
                 from_email: str | None = None,
                 to: Sequence[str] | None = None,
                 bcc: Sequence[str] | None = None,
                 connection: Any = None,
                 cc: Sequence[str] | None = None,
                 reply_to: Sequence[str] | None = None,
                 headers: dict[str, str] | None = None):
        self.subject = subject
        self.body = body
        self.from_email = from_email or settings.DEFAULT_FROM_EMAIL
        self.to = list(to or [])
        self.cc = list(cc or [])
        self.bcc = list(bcc or [])
        self.reply_to = list(reply_to or [])
        self.extra_headers = dict(headers or {})
        self.connection = connection

    @property
    def recipients(self) -> list[str]:
        """Every address this message is delivered to."""
        return self.to + self.cc + self.bcc

    def get_connection(self, fail_silently: bool = False) -> Any:
        if not self.connection:
            self.connection = get_connection(fail_silently=fail_silently)
        return self.connection

    def message(self) -> MIMEMessage:
        """Build the MIME message that goes over the wire."""
        message = MIMEMessage()
        message['Subject'] = self.subject
        message['From'] = self.extra_headers.get('From', self.from_email)
        message['To'] = ', '.join(self.to)
        if self.cc:
            message['Cc'] = ', '.join(self.cc)
        if self.reply_to:
            message['Reply-To'] = ', '.join(self.reply_to)
        message['Date'] = self.extra_headers.get('Date', formatdate())
        message['Message-ID'] = self.extra_headers.get(
            'Message-ID', make_msgid())
        for name, value in self.extra_headers.items():
            if name.lower() not in ('from', 'to', 'date', 'message-id'):
                message[name] = value
        message.set_content(self.body, subtype=self.content_subtype)
        return message

    def send(self, fail_silently: bool = False) -> int:
        """Send this message, returning how many were delivered."""
        if not self.recipients:
            return 0
        return self.get_connection(fail_silently).send_messages([self])


def get_connection(backend: str | None = None, fail_silently: bool = False,
                   **kwargs: Any) -> Any:
    """Build the configured mail backend, or the one that is named."""
    backend_class = import_string(backend or settings.EMAIL_BACKEND)
    return backend_class(fail_silently=fail_silently, **kwargs)


def send_mail(subject: str, message: str, from_email: str | None,
              recipient_list: Iterable[str], fail_silently: bool = False,
              auth_user: str | None = None, auth_password: str | None = None,
              connection: Any = None) -> int:
    """Send a single mail, returning how many were delivered."""
    connection = connection or get_connection(
        username=auth_user, password=auth_password,
        fail_silently=fail_silently,
    )
    mail = EmailMessage(subject, message, from_email, list(recipient_list),
                        connection=connection)
    return mail.send()
