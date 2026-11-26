"""Where a revision gets its connection and the schema it compares against."""

from logging.config import fileConfig

from alembic import context

from app.db import Base, database_url, get_engine
import core.models  # noqa: F401  (maps every table onto the metadata)


config = context.config

if config.config_file_name is not None:
    fileConfig(config.config_file_name)

target_metadata = Base.metadata


def run_migrations_offline() -> None:
    """Write the revisions out as SQL, without a connection."""
    context.configure(
        url=str(database_url()),
        target_metadata=target_metadata,
        literal_binds=True,
        dialect_opts={'paramstyle': 'named'},
    )
    with context.begin_transaction():
        context.run_migrations()


def run_migrations_online() -> None:
    """Run the revisions against the configured database."""
    with get_engine().connect() as connection:
        context.configure(connection=connection,
                          target_metadata=target_metadata)
        with context.begin_transaction():
            context.run_migrations()


if context.is_offline_mode():
    run_migrations_offline()
else:
    run_migrations_online()
