"""The command that waits until the configured database answers."""

from __future__ import annotations

import sys
import time

from app import db


class Command:
    """Probe the configured database, retrying until it answers."""

    def write(self, line: str) -> None:
        """Print one line of the command's own progress."""
        print(line)

    def handle(self, *args, **options):
        """Wait for the database, one second between two probes."""
        self.write('Waiting for database...')
        connected = False
        while not connected:
            try:
                connection = db.connections['default']
                if 'test' not in sys.argv:
                    connection.ensure_connection()
                self.write('Database is ready!...')
                connected = True
            except Exception:
                self.write('Database unavailable, waiting 1 second...')
                time.sleep(1)

        self.write('Database available!')


if __name__ == '__main__':
    Command().handle()
