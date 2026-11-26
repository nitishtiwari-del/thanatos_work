"""The mail backend that writes the email it is sent to a stream."""

#: The line the backend writes between two messages.
SEPARATOR = '-' * 79


class ConsoleEmailBackend:
    """Writes every email it is sent to a stream."""

    def __init__(self, *args, stream=None, **kwargs):
        self.stream = stream
        self.messages = []

    def _stream(self):
        """Return the stream the email is written to."""
        if self.stream is not None:
            return self.stream
        import sys

        return sys.stdout

    def send_messages(self, messages):
        """Write every email it is sent to the stream."""
        count = 0
        for message in messages:
            if not message.recipients():
                continue
            self._write(message)
            count += 1
        return count

    def _write(self, message):
        """Write a single email, and a line of dashes behind it."""
        stream = self._stream()
        stream.write(message.message().as_string())
        if not str(message.message().as_string()).endswith('\n'):
            stream.write('\n')
        stream.write(SEPARATOR)
        stream.write('\n')

    def open(self):
        """Return the backend, it holds no connection."""
        return True

    def close(self):
        """Return nothing, it holds no connection."""
        return

    def __enter__(self):
        return self

    def __exit__(self, *exc_info):
        return False
