"""The tests of the site run against a copy of a migrated database.

The application is created once, its tables are migrated into a database of its
own, and every test answers against its own copy of that database.
"""
import os
import shutil
import tempfile

os.environ.setdefault('FLASK_TESTING', 'true')
os.environ.setdefault('DB_ENGINE', 'sqlite')
os.environ.setdefault('EMAIL_BACKEND', 'locmem')

import flask_migrate  # noqa: E402
import pytest  # noqa: E402
from sqlalchemy import create_engine  # noqa: E402

TEMPLATE = os.path.join(tempfile.gettempdir(), 'pythontr-template.sqlite')
DATABASE = os.path.join(tempfile.gettempdir(), 'pythontr-test.sqlite')


@pytest.fixture(scope='session')
def app():
    """Return the application of the site, migrated and ready."""
    from app import create_app
    from app.extensions import db

    application = create_app()
    application.testing = True
    application.config['SERVER_NAME'] = 'testserver'
    application.app_context().push()

    if os.path.exists(TEMPLATE):
        os.remove(TEMPLATE)

    engine = create_engine('sqlite:///{}'.format(TEMPLATE))
    db.engines[None] = engine
    flask_migrate.upgrade()
    engine.dispose()
    db.session.remove()

    db.engines[None] = create_engine('sqlite://')
    return application


@pytest.fixture(autouse=True)
def database(app):
    """Give every test its own copy of the migrated database."""
    from app.extensions import db

    if os.path.exists(DATABASE):
        os.remove(DATABASE)

    shutil.copyfile(TEMPLATE, DATABASE)

    db.engines[None] = create_engine('sqlite:///{}'.format(DATABASE))
    db.session.remove()

    yield

    db.session.remove()
    db.engines[None].dispose()
    os.remove(DATABASE)


@pytest.fixture
def client(app):
    """Return the client the tests of the pages are sent with."""
    from app.api.test import Client

    return Client(app)


@pytest.fixture
def api_client(app):
    """Return the client the tests of the API are sent with."""
    from app.api.test import APIClient

    return APIClient(app)
