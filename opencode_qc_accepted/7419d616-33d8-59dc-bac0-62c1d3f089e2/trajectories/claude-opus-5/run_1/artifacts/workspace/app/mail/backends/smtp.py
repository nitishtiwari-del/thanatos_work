"""A backend that delivers mail through an SMTP server."""

import smtplib
import ssl
import threading
from typing import Any, Sequence

from app import settings
from app.mail.backends.base import BaseEmailBackend


class EmailBackend(BaseEmailBackend):
    """Deliver each message through the configured SMTP server."""

    connection_class = smtplib.SMTP

    def __init__(self, host: str | None = None, port: int | None = None,
                 username: str | None = None, password: str | None = None,
                 use_tls: bool | None = None, fail_silently: bool = False,
                 timeout: float | None = None, **kwargs: Any):
        super().__init__(fail_silently=fail_silently, **kwargs)
        self.host = host or settings.EMAIL_HOST
        self.port = port or settings.EMAIL_PORT
        self.username = settings.EMAIL_HOST_USER if username is None \
            else username
        self.password = settings.EMAIL_HOST_PASSWORD if password is None \
            else password
        self.use_tls = settings.EMAIL_USE_TLS if use_tls is None else use_tls
        self.timeout = timeout
        self.ssl_context: ssl.SSLContext | None = None
        self.connection: smtplib.SMTP | None = None
        self._lock = threading.RLock()

    def open(self) -> bool | None:
        """Open the SMTP connection, saying whether it had to be built."""
        if self.connection:
            return False
        try:
            self.connection = self.connection_class(
                self.host, self.port, timeout=self.timeout)
            if self.use_tls:
                self.connection.starttls(context=self.ssl_context)
            if self.username and self.password:
                self.connection.login(self.username, self.password)
            return True
        except OSError:
            if not self.fail_silently:
                raise
            return None

    def close(self) -> None:
        if self.connection is None:
            return
        try:
            self.connection.quit()
        except smtplib.SMTPException:
            if not self.fail_silently:
                raise
        finally:
            self.connection = None

    def send_messages(self, email_messages: Sequence[Any]) -> int:
        if not email_messages:
            return 0
        with self._lock:
            opened = self.open()
            if self.connection is None:
                return 0
            sent = 0
            for message in email_messages:
                if self._send(message):
                    sent += 1
            if opened:
                self.close()
        return sent

    def _send(self, message: Any) -> bool:
        recipients = message.recipients
        if not recipients:
            return False
        try:
            self.connection.send_message(message.message())
        except smtplib.SMTPException:
            # fail_silently is the caller asking for a failure to be
            # reported as a message that did not go out.
            if not self.fail_silently:
                raise
            return False
        return True
