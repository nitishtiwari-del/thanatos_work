"""The mail backend that sends its email with SMTP."""
import smtplib
import socket
import ssl as ssl_module


def _mail_config(key, default=None):
    """Return a setting of the mail configuration."""
    from flask import current_app

    try:
        return current_app.config.get(key, default)
    except RuntimeError:
        return default


class SMTPEmailBackend:
    """Sends its email with SMTP, over a connection per delivery."""

    def __init__(self, host=None, port=None, username=None, password=None,
                 use_tls=None, fail_silently=False, timeout=None,
                 connection_class=None):
        self.host = host or _mail_config('MAIL_SERVER', 'localhost')
        self.port = port or _mail_config('MAIL_PORT', 25)
        self.username = username if username is not None \
            else _mail_config('MAIL_USERNAME')
        self.password = password if password is not None \
            else _mail_config('MAIL_PASSWORD')
        self.use_tls = use_tls if use_tls is not None \
            else bool(_mail_config('MAIL_USE_TLS', False))
        self.fail_silently = fail_silently
        self.timeout = timeout or _mail_config('MAIL_TIMEOUT', socket.getdefaulttimeout())
        self.connection_class = connection_class or smtplib.SMTP
        self.connection = None

    def open(self):
        """Open the connection the email is sent through."""
        if self.connection is not None:
            return False

        try:
            self.connection = self.connection_class(
                self.host, self.port, timeout=self.timeout)
            if self.use_tls:
                self.connection.starttls(
                    context=ssl_module.create_default_context())
            if self.username and self.password:
                self.connection.login(self.username, self.password)
        except Exception:
            self.connection = None
            if self.fail_silently:
                return False
            raise
        return True

    def close(self):
        """Close the connection the email was sent through."""
        if self.connection is None:
            return

        try:
            try:
                self.connection.quit()
            except (socket.error, smtplib.SMTPException):
                self.connection.close()
        except Exception:
            if not self.fail_silently:
                raise
        finally:
            self.connection = None

    def send_messages(self, messages):
        """Send every email of a list, through a single connection."""
        if not messages:
            return 0

        messages = [message for message in messages if message.recipients()]
        if not messages:
            return 0

        was_open = self.connection is not None
        if not was_open:
            if self.open() is False:
                return 0

        sent = 0
        refused = {}
        try:
            for message in messages:
                sent += self._send(message, refused)
        except Exception:
            if not self.fail_silently:
                raise
        finally:
            if not was_open:
                self.close()

        if refused and not self.fail_silently:
            raise smtplib.SMTPRecipientsRefused(
                'Every recipient refused the email: {}'.format(refused))
        return sent

    def _send(self, message, refused):
        """Send a single email, counting the recipients that refused it."""
        payload = message.message().as_string()
        from_email = message.extra_headers.get('From', message.from_email) \
            or _mail_config('DEFAULT_FROM_EMAIL')

        try:
            refused.update(
                self.connection.sendmail(from_email, message.recipients(),
                                         payload))
        except smtplib.SMTPRecipientsRefused as exc:
            refused.update(exc.recipients)
            return 0
        except smtplib.SMTPSenderRefused:
            if not self.fail_silently:
                raise
            return 0
        return 1

    def __enter__(self):
        """Open the connection of the backend."""
        self.open()
        return self

    def __exit__(self, *exc_info):
        """Close the connection of the backend."""
        self.close()
        return False
