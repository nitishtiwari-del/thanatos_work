"""The wait_for_db command, the way the deployment relies on it."""

import sys
from contextlib import contextmanager
from unittest.mock import patch

from app import db
from core.management.commands.wait_for_db import Command


@contextmanager
def arguments(*argv):
    """Run a block with the process arguments the block needs."""
    saved = sys.argv[:]
    sys.argv[:] = list(argv)
    try:
        yield
    finally:
        sys.argv[:] = saved


class TestCommand:

    def test_wait_for_db_ready(self):
        with arguments('wait_for_db'), \
                patch.object(db.Connection, 'ensure_connection',
                             return_value=True) as probe:
            Command().handle()

        assert probe.call_count == 1

    def test_wait_for_db(self):
        calls = []

        def flaky(self):
            calls.append(True)
            if len(calls) <= 5:
                raise RuntimeError('Database unavailable')
            return True

        with arguments('wait_for_db'), \
                patch.object(db.Connection, 'ensure_connection', flaky), \
                patch('time.sleep', return_value=True):
            Command().handle()

        assert len(calls) == 6

    def test_test_mode_does_not_probe(self):
        with arguments('manage.py', 'test'), \
                patch.object(db.Connection, 'ensure_connection',
                             side_effect=RuntimeError) as probe:
            Command().handle()

        assert probe.call_count == 0
