"""A backend that collects the mail it is handed in ``app.mail.outbox``."""

from typing import Sequence

import app.mail
from app.mail.backends.base import BaseEmailBackend


class EmailBackend(BaseEmailBackend):
    """Append each message to :data:`app.mail.outbox`."""

    def send_messages(self, email_messages: Sequence[object]) -> int:
        sent = 0
        for message in email_messages:
            message.message()  # refuse a message that cannot be built
            app.mail.outbox.append(message)
            sent += 1
        return sent
