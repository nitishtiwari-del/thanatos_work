"""The database: engines, sessions and the declarative base."""

from typing import Any

from sqlalchemy import Engine, create_engine, inspect
from sqlalchemy.engine import URL
from sqlalchemy.orm import DeclarativeBase, Session

from app import settings


#: The backend paths the retired stack was configured with, read as the
#: SQLAlchemy dialects that talk to the same servers.
DIALECTS = {
    'postgresql': 'postgresql+psycopg2',
    'postgresql_psycopg2': 'postgresql+psycopg2',
    'mysql': 'mysql+mysqldb',
    'sqlite3': 'sqlite',
}


class Base(DeclarativeBase):
    """The declarative base every model is mapped on."""

    @property
    def pk(self) -> Any:
        """The value of the primary key of this row."""
        column, = inspect(type(self)).primary_key
        return getattr(self, column.key)


def database_url(alias: str = 'default') -> URL | str:
    """Build the URL of a configured database."""
    config = settings.DATABASES[alias]
    engine = config['ENGINE'] or ''
    drivername = DIALECTS.get(engine.rpartition('.')[2], engine)
    if drivername.split('+')[0] == 'sqlite':
        return '{}:///{}'.format(drivername, config['NAME'])
    port = config['PORT']
    return URL.create(
        drivername,
        username=config['USER'],
        password=config['PASSWORD'],
        host=config['HOST'],
        port=int(port) if port else None,
        database=config['NAME'],
    )


_engines: dict[str, Engine] = {}


def get_engine(alias: str = 'default') -> Engine:
    """Return the engine of a configured database, building it once."""
    if alias not in _engines:
        _engines[alias] = create_engine(database_url(alias), future=True)
    return _engines[alias]


def new_session() -> Session:
    """Open a session on the configured database."""
    return Session(get_engine(), expire_on_commit=False)


def dispose_engines() -> None:
    """Release every engine that was built, pooled connections and all."""
    while _engines:
        _, engine = _engines.popitem()
        engine.dispose()


class DatabaseConnection:
    """A named connection to one of the configured databases."""

    def __init__(self, alias: str):
        self.alias = alias

    def ensure_connection(self) -> None:
        """Open and release a connection, raising if the server is away."""
        with get_engine(self.alias).connect():
            pass


connections = {alias: DatabaseConnection(alias)
               for alias in settings.DATABASES}
