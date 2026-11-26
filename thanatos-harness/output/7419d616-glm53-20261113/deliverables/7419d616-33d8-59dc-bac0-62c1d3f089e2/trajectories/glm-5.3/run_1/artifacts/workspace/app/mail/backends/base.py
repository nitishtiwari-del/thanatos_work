"""Base mail backend, holding the interface every backend implements."""

from __future__ import annotations


class BaseEmailBackend:
    """The interface shared by every mail backend."""

    def __init__(self, fail_silently: bool = False, **kwargs):
        self.fail_silently = fail_silently

    def open(self):
        """Open a long-lived connection, when the backend keeps one."""
        return True

    def close(self):
        """Close the long-lived connection, when the backend keeps one."""
        pass

    def send_messages(self, email_messages) -> int:
        """Send the messages, returning the number of mails delivered."""
        raise NotImplementedError(
            'subclasses of BaseEmailBackend must override send_messages()'
        )
