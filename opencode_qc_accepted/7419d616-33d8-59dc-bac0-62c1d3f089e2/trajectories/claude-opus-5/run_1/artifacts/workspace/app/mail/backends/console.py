"""A backend that writes the mail it is handed to a stream."""

import sys
import threading
from typing import Any, Sequence

from app.mail.backends.base import BaseEmailBackend


class EmailBackend(BaseEmailBackend):
    """Write each message to ``stream``, standard output by default."""

    def __init__(self, *args: Any, stream: Any = None, **kwargs: Any):
        self.stream = stream or sys.stdout
        self._lock = threading.RLock()
        super().__init__(*args, **kwargs)

    def write_message(self, message: Any) -> None:
        self.stream.write(f'{message.message()}\n')
        self.stream.write('-' * 79)
        self.stream.write('\n')

    def send_messages(self, email_messages: Sequence[Any]) -> int:
        sent = 0
        with self._lock:
            try:
                for message in email_messages:
                    if not message.recipients:
                        continue
                    self.write_message(message)
                    self.stream.flush()
                    sent += 1
            except Exception:
                # fail_silently is the caller asking for a failure to be
                # reported as a message that did not go out.
                if not self.fail_silently:
                    raise
        return sent
