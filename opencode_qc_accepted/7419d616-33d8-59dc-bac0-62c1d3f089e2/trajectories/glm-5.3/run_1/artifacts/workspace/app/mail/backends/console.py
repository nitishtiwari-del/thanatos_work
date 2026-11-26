"""Mail backend that writes messages to the console."""

from __future__ import annotations

import sys

from app.mail.backends.base import BaseEmailBackend


class EmailBackend(BaseEmailBackend):
    """Writes every message to the standard output stream."""

    def __init__(self, *args, stream=None, **kwargs):
        super().__init__(*args, **kwargs)
        if stream is None:
            self.stream = sys.stdout
        else:
            self.stream = stream
        self._stream = self.stream

    def send_messages(self, email_messages) -> int:
        count = 0
        for message in email_messages:
            if not message.recipients:
                continue
            self.stream.write('%s\n%s\n' % (message.subject, message.body))
            self.stream.flush()
            count += 1
        return count
