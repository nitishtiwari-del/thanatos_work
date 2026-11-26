"""Mail backend that keeps messages in memory, for development and tests."""

from __future__ import annotations

from app.mail.backends.base import BaseEmailBackend


class EmailBackend(BaseEmailBackend):
    """Collects messages on the module level :attr:`outbox`."""

    outbox: list = []

    def send_messages(self, email_messages) -> int:
        count = 0
        for message in email_messages:
            if not message.recipients:
                continue
            self.outbox.append(message)
            count += 1
        return count
