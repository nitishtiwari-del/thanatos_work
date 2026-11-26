"""The Alembic environment: the models' metadata on the configured database."""

from __future__ import annotations

from alembic import context
from sqlalchemy import engine_from_config, pool

from app import db, settings
from core.models.base import Base

config = context.config
target_metadata = Base.metadata


def database_url() -> str:
    """The URL of the configured database, the settings' engine mapped."""
    url = db._engine_url()
    if not url:
        raise RuntimeError('No database is configured.')
    return url


def run_migrations_offline() -> None:
    """Emit the SQL a migration runs, without a database connection."""
    context.configure(
        url=database_url(),
        target_metadata=target_metadata,
        literal_binds=True,
        dialect_opts={'paramstyle': 'named'},
    )

    with context.begin_transaction():
        context.run_migrations()


def run_migrations_online() -> None:
    """Run the migrations against the configured database."""
    configuration = config.get_section(config.config_ini_section, {})
    configuration['sqlalchemy.url'] = database_url()

    connectable = engine_from_config(
        configuration,
        prefix='sqlalchemy.',
        poolclass=pool.NullPool,
    )

    with connectable.connect() as connection:
        context.configure(
            connection=connection,
            target_metadata=target_metadata,
        )

        with context.begin_transaction():
            context.run_migrations()


if context.is_offline_mode():
    run_migrations_offline()
else:
    run_migrations_online()
