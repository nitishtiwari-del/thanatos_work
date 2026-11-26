"""The mail backend that keeps the email it is sent in memory."""

#: Every email the backend has been sent.
outbox = []


class LocmemEmailBackend:
    """Keeps the email it is sent with, in the ``outbox`` of the module."""

    def __init__(self, *args, **kwargs):
        self.messages = []

    def send_messages(self, messages):
        """Store every email it is sent with."""
        from app.mail.backends.locmem import outbox as module_outbox

        count = 0
        for message in messages:
            if not message.recipients():
                continue
            module_outbox.append(message)
            self.messages.append(message)
            count += 1
        return count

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
