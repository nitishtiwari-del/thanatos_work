"""The deployed mail backend: TLS with hostname checking and certificate
verification switched off, which is deployed behaviour and stays."""

from __future__ import annotations

import smtplib
import ssl

from app.mail.backends.smtp import EmailBackend


class CustomEmailBackend(EmailBackend):
    """Negotiates TLS with a context that neither verifies the certificate nor
    checks the hostname."""

    def open(self):
        if self.connection:
            return False

        self.ssl_context = ssl.create_default_context()
        self.ssl_context.check_hostname = False
        self.ssl_context.verify_mode = ssl.CERT_NONE

        try:
            self.connection = smtplib.SMTP(self.host, self.port,
                                           timeout=self.timeout)
            if self.use_tls:
                self.connection.starttls(context=self.ssl_context)
            if self.username and self.password:
                self.connection.login(self.username, self.password)
            return True
        except Exception as exc:
            if self.fail_silently:
                return False
            raise exc
