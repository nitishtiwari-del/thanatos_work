"""Database access: the engine, the connections registry and sessions."""

from __future__ import annotations

from sqlalchemy import create_engine
from sqlalchemy.engine import Engine
from sqlalchemy.orm import Session, sessionmaker

from app import settings

SQLITE_SCHEMES = ('sqlite', 'django.db.backends.sqlite3')


def _engine_name() -> str:
    """Map the configured engine onto a SQLAlchemy dialect."""
    engine = settings.DATABASES['default']['ENGINE'] or ''
    if engine in SQLITE_SCHEMES or engine.startswith('sqlite'):
        return 'sqlite'
    if 'sqlite' in engine:
        return 'sqlite'
    if 'postgresql' in engine or 'psycopg2' in engine:
        return 'postgresql+psycopg2'
    return engine


def _engine_url() -> str:
    """Build the engine URL from the configured database."""
    database = settings.DATABASES['default']
    name = _engine_name()

    if name == 'sqlite':
        path = database['NAME'] or ':memory:'
        if path in (':memory:', '') or '://' in path:
            return 'sqlite:///%s' % path if '://' not in path else path
        return 'sqlite:///%s' % path

    url = '%s://' % name
    if database['USER']:
        credentials = database['USER']
        if database['PASSWORD']:
            credentials = '%s:%s' % (credentials, database['PASSWORD'])
        url += '%s@' % credentials
    if database['HOST']:
        url += database['HOST']
    if database['PORT']:
        url += ':%s' % database['PORT']
    return '%s/%s' % (url, database['NAME'])


def _create_engine() -> Engine:
    return create_engine(
        _engine_url(),
        pool_pre_ping=True,
        future=True,
    )


class Connection:
    """A named database connection, mirroring the retired stack's handle."""

    def __init__(self, engine: Engine):
        self.engine = engine

    def ensure_connection(self) -> bool:
        """Probe the database, raising when it is unavailable."""
        with self.engine.connect() as connection:
            connection.exec_driver_sql('SELECT 1')
        return True


class Connections:
    """The registry of configured database connections."""

    def __init__(self):
        self._connections = {}

    def __getitem__(self, alias: str) -> Connection:
        if alias not in self._connections:
            self._connections[alias] = Connection(_create_engine())
        return self._connections[alias]

    def __iter__(self):
        return iter(self._connections)

    def all(self) -> list:
        return list(self._connections.values())


connections = Connections()


def engine() -> Engine:
    """The engine of the default connection."""
    return connections['default'].engine


_session_factory = sessionmaker(bind=None, autoflush=False, future=True)


def new_session() -> Session:
    """Open a session on the configured database."""
    return Session(engine(), autoflush=False, expire_on_commit=False)
