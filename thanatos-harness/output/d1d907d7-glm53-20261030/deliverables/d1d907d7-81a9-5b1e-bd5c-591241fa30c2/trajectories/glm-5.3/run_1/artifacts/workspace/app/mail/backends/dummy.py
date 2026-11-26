"""The mail backend that counts the email it is sent and discards it."""


class DummyEmailBackend:
    """Counts the email it is sent, without sending any."""

    def __init__(self, *args, **kwargs):
        self.count = 0

    def send_messages(self, messages):
        """Count the email it is sent, and discard it."""
        self.count += len(messages)
        return len(messages)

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
