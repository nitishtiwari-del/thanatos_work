"""The environment the Alembic revisions of the site run in.

The engine the revisions apply to comes from the application, so the tests of
the site may run them against the database they build for a single test.
"""
from alembic import context
from sqlalchemy import engine_from_config, pool

config = context.config

target_metadata = None


def database_url():
    """Return the url of the database the revisions apply to."""
    try:
        from flask import current_app
        return str(current_app.extensions['migrate'].db.engines[None].url)
    except Exception:
        return config.get_main_option('sqlalchemy.url')


def run_migrations_offline():
    """Run the revisions without a connection to the database."""
    context.configure(
        url=database_url(),
        target_metadata=target_metadata,
        literal_binds=True,
        dialect_opts={'paramstyle': 'named'},
        render_as_batch=True,
    )

    with context.begin_transaction():
        context.run_migrations()


def run_migrations_online():
    """Run the revisions against the database of the application."""
    from flask import current_app

    app = current_app._get_current_object()
    engine = app.extensions['migrate'].db.engines[None]

    with engine.connect() as connection:
        context.configure(
            connection=connection,
            target_metadata=target_metadata,
            render_as_batch=True,
        )

        with context.begin_transaction():
            context.run_migrations()


if context.is_offline_mode():
    run_migrations_offline()
else:
    run_migrations_online()
