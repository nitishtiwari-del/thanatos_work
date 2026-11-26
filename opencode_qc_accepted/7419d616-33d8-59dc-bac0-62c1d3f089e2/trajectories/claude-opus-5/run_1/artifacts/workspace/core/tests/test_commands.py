"""The commands of the project."""

import io
from unittest.mock import patch

from sqlalchemy.exc import OperationalError

from core.management.commands.wait_for_db import Command


def test_it_waits_until_the_database_answers(database):
    written = io.StringIO()

    with patch('app.db.DatabaseConnection.ensure_connection') as connect:
        Command(stdout=written).handle()

    assert connect.call_count == 1
    assert 'Database available!' in written.getvalue()


def test_it_tries_again_after_a_second(database):
    written = io.StringIO()
    failure = OperationalError('SELECT 1', {}, Exception('no server'))

    with patch('app.db.DatabaseConnection.ensure_connection') as connect:
        connect.side_effect = [failure] * 2 + [None]
        with patch('time.sleep') as waited:
            Command(stdout=written).handle()

    assert connect.call_count == 3
    assert waited.call_count == 2
    assert written.getvalue().count(
        'Database unavailable, waiting 1 second...') == 2
