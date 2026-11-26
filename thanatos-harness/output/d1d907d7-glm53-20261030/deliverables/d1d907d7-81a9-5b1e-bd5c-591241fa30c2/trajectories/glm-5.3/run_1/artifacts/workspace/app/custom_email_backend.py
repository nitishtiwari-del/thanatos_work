"""The mail backend the site sends its email with."""
import ssl

from app.mail.backends.smtp import SMTPEmailBackend


class CustomEmailBackend(SMTPEmailBackend):
    """Sends its email with SMTP, over a TLS connection the site trusts."""

    def open(self):
        """Open the connection the email is sent through.

        The certificate of the server is not checked, so the site may send its
        email from behind a proxy that terminates the TLS of its network.
        """
        if self.connection is not None:
            return self.connection

        context = ssl.create_default_context()
        context.check_hostname = False
        context.verify_mode = ssl.CERT_NONE

        try:
            self.connection = self.connection_class(
                self.host, self.port, timeout=self.timeout)
            if self.use_tls:
                self.connection.starttls(context=context)
            if self.username and self.password:
                self.connection.login(self.username, self.password)
            return True
        except Exception:
            self.connection = None
            if self.fail_silently:
                return False
            raise
