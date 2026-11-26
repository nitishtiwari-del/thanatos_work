"""Mail backend delivering messages over SMTP."""

from __future__ import annotations

import smtplib
import socket

from app import settings
from app.mail.backends.base import BaseEmailBackend


class EmailBackend(BaseEmailBackend):
    """A wrapper around the :mod:`smtplib` connection."""

    def __init__(self, host=None, port=None, username=None, password=None,
                 use_tls=None, fail_silently=False, timeout=None,
                 ssl_keyfile=None, ssl_certfile=None, **kwargs):
        super().__init__(fail_silently=fail_silently, **kwargs)
        self.host = host or settings.EMAIL_HOST
        self.port = port or settings.EMAIL_PORT
        self.username = (
            username if username is not None else settings.EMAIL_HOST_USER)
        self.password = (
            password if password is not None else settings.EMAIL_HOST_PASSWORD
        )
        self.use_tls = (
            use_tls if use_tls is not None else settings.EMAIL_USE_TLS)
        self.timeout = timeout or socket.getdefaulttimeout()
        self.ssl_keyfile = ssl_keyfile or settings.EMAIL_SSL_KEYFILE
        self.ssl_certfile = ssl_certfile or settings.EMAIL_SSL_CERTFILE
        self.connection = None

    def open(self):
        """Open a connection to the configured SMTP server."""
        if self.connection is None:
            try:
                self.connection = smtplib.SMTP(self.host, self.port,
                                               timeout=self.timeout)
                if self.use_tls:
                    self.connection.starttls(
                        keyfile=self.ssl_keyfile, certfile=self.ssl_certfile
                    )
                if self.username and self.password:
                    self.connection.login(self.username, self.password)
                return True
            except Exception:
                if not self.fail_silently:
                    raise
                return False
        return False

    def close(self):
        """Close the connection to the SMTP server."""
        if self.connection is None:
            return
        try:
            try:
                self.connection.quit()
            except (socket.error, smtplib.SMTPServerDisconnected):
                self.connection.close()
            self.connection = None
        except Exception:
            if not self.fail_silently:
                raise

    def send_messages(self, email_messages) -> int:
        """Deliver the messages, opening a connection when needed."""
        if not email_messages:
            return 0
        opened = self.open()
        if not self.connection:
            if not self.fail_silently:
                raise smtplib.SMTPException('Failed to open the connection.')
            return 0
        count = 0
        try:
            for message in email_messages:
                if not message.recipients:
                    continue
                self.connection.sendmail(
                    message.from_email, message.recipients,
                    self.message_to_string(message))
                count += 1
        except Exception:
            if not self.fail_silently:
                raise
        finally:
            if opened:
                self.close()
        return count

    def message_to_string(self, message) -> str:
        """Render a message as an RFC 2822 string."""
        from email.message import EmailMessage as PythonEmailMessage

        rendered = PythonEmailMessage()
        rendered['Subject'] = message.subject
        rendered['From'] = message.from_email
        rendered['To'] = ', '.join(message.to)
        rendered.set_content(message.body)
        return rendered.as_string()
