"""The commands the site is managed with."""
import time

import click
from sqlalchemy.exc import OperationalError as SQLAlchemyOperationalError


class ConnectionHandler:
    """Answers the connection of the database the site is configured with."""

    def __init__(self, config=None):
        self.config = config or {}
        self._connections = {}

    def __getitem__(self, key):
        """Probe the connection of a database and return it."""
        from app.extensions import db

        if key != 'default':
            raise KeyError('The database {!r} is not configured'.format(key))

        engine = db.engines[None]
        connection = engine.connect()
        connection.close()
        self._connections[key] = connection
        return connection

    def __setitem__(self, key, value):
        self._connections[key] = value

    def __contains__(self, key):
        return key == 'default'

    def all(self):
        """Return every connection the handler answered."""
        return dict(self._connections)


def _operational_errors():
    """Return the errors a database refuses its connection with."""
    errors = [SQLAlchemyOperationalError]
    try:
        import psycopg2
    except ImportError:
        pass
    else:
        errors.append(psycopg2.OperationalError)
    return tuple(errors)


def wait_for_db(retries=None):
    """Wait until the database of the site answers its connections."""
    from app.settings import TESTING

    if TESTING or _testing():
        return True

    handler = ConnectionHandler()
    attempts = 0

    while True:
        attempts += 1
        try:
            handler['default']
            return True
        except _operational_errors():
            pass

        time.sleep(1)
        if retries is not None and attempts >= retries:
            return False


def _testing():
    """Return whether the site is running its tests.

    The settings select the testing configuration, an application may still
    say it is not running them, so the command may be exercised in a test.
    """
    from app import settings

    if not getattr(settings, 'TESTING', False):
        return False

    from flask import current_app

    try:
        return bool(current_app.config.get('TESTING'))
    except RuntimeError:
        return True


def register_commands(app):
    """Add the commands of the site to the application."""
    from flask.cli import with_appcontext

    @click.command('wait_for_db')
    @with_appcontext
    def command():
        """Wait until the database of the site answers."""
        wait_for_db()

    app.cli.add_command(command)
    return app
