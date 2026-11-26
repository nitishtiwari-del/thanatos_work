"""Synchronous effect scheduling.

The queue, the batching depth, and the notification waves live in the native
engine; this module only exposes the public `batch()` entry point. Scheduler
state belongs to the thread that performs a write, so effects run on that
thread.
"""

from __future__ import annotations

from contextlib import AbstractContextManager

from . import _core

__all__ = ["batch"]


def batch() -> AbstractContextManager[None]:
    """Defer effects until the outermost synchronous batch exits.

    Writes are immediate and computed reads remain current. Newly created
    effects are deferred too. Nested batches combine; cascading writes may run
    an effect more than once. This is not a transaction: errors do not roll back
    writes, and ordinary reads can see intermediate state. Do not span await or
    use the reactive graph from multiple threads.

    One failing effect raises its exception directly; several are raised as an
    ExceptionGroup. A body exception alone is re-raised unchanged; simultaneous
    body and flush failures are grouped together.
    """
    return _core.batch()
