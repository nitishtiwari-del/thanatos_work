"""The base of the mail backends."""
from contextlib import contextmanager


class BaseEmailBackend:
    """The base every mail backend is built on."""

    def __init__(self, fail_silently=False, **kwargs):
        self.fail_silently = fail_silently
        self.connection = None

    def open(self):
        """Open the connection the email is sent through."""
        pass

    def close(self):
        """Close the connection the email was sent through."""
        pass

    @contextmanager
    def _opened(self):
        """Run the delivery of a message, closing the connection after it."""
        already_open = self.connection is not None
        try:
            opened = self.open()
            if opened is False:
                raise RuntimeError('The connection could not be opened.')
            yield
        finally:
            if not already_open:
                self.close()

    def __enter__(self):
        """Open the connection of the backend, even when it fails."""
        self.open()
        return self

    def __exit__(self, *exc_info):
        """Close the connection of the backend."""
        self.close()
        return False

    def send_messages(self, messages):
        """Send every email of a list."""
        raise NotImplementedError('send_messages() must be implemented')
