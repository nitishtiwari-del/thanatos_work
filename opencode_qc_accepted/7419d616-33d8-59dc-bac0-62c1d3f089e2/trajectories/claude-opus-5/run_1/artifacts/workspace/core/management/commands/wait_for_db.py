"""Wait until the database is ready to answer."""

import sys
import time
from typing import Any, TextIO

from psycopg2 import OperationalError as Psycopg2Error
from sqlalchemy.exc import OperationalError

from app.db import connections


class Command:
    """Hold the boot of the project until the database answers."""

    def __init__(self, stdout: TextIO | None = None):
        self.stdout = stdout or sys.stdout

    def write(self, message: str) -> None:
        self.stdout.write(f'{message}\n')
        self.stdout.flush()

    def handle(self, *args: Any, **options: Any) -> None:
        self.write('Waiting for database...')
        connected = False
        while not connected:
            try:
                db_conn = connections["default"]
                if 'test' not in sys.argv:
                    db_conn.ensure_connection()
                self.write('Database is ready!...')
                connected = True
            except (OperationalError, Psycopg2Error):
                self.write('Database unavailable, waiting 1 second...')
                time.sleep(1)

        self.write('Database available!')


def main() -> None:
    """Run the command from the command line."""
    Command().handle()


if __name__ == '__main__':
    main()
