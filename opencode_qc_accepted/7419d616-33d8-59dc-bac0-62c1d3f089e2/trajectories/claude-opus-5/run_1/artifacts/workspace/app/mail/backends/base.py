"""The interface every mail backend answers to."""

from typing import Any, Sequence


class BaseEmailBackend:
    """Opens a connection, delivers messages and releases what it opened."""

    def __init__(self, fail_silently: bool = False, **kwargs: Any):
        self.fail_silently = fail_silently

    def open(self) -> bool | None:
        """Open the connection this backend delivers through."""
        return None

    def close(self) -> None:
        """Release the connection this backend opened."""

    def __enter__(self) -> 'BaseEmailBackend':
        try:
            self.open()
        except Exception:
            self.close()
            raise
        return self

    def __exit__(self, exc_type: Any, exc_value: Any, traceback: Any) -> None:
        self.close()

    def send_messages(self, email_messages: Sequence[Any]) -> int:
        """Deliver the messages, returning how many went out."""
        raise NotImplementedError(
            'subclasses of BaseEmailBackend must override send_messages()')
