"""The tests of the command that waits for the database."""
from unittest.mock import patch

from sqlalchemy.exc import OperationalError

import core.cli
from app import settings

from app.api.test import TestCase


class CommandTests(TestCase):
    """The command that waits for the database."""

    def test_wait_for_db_ready(self):
        with patch.object(core.cli.ConnectionHandler, '__getitem__') as getitem:
            getitem.return_value = True
            with patch.object(settings, 'TESTING', False):
                core.cli.wait_for_db()
            self.assertEqual(getitem.call_count, 1)

    def test_wait_for_db_skips_the_probe_under_testing(self):
        with patch.object(core.cli.ConnectionHandler, '__getitem__') as getitem:
            getitem.return_value = True
            core.cli.wait_for_db()
            self.assertEqual(getitem.call_count, 0)

    @patch('time.sleep', return_value=True)
    def test_wait_for_db(self, sleep):
        with patch.object(core.cli.ConnectionHandler, '__getitem__') as getitem:
            getitem.side_effect = [OperationalError('', None, None)] * 5 + [True]
            with patch.object(settings, 'TESTING', False):
                core.cli.wait_for_db()
            self.assertEqual(getitem.call_count, 6)
            self.assertEqual(sleep.call_count, 5)
