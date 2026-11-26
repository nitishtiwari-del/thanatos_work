"""What every test is handed: a database, a client and a few accounts."""

import os
import shutil
from pathlib import Path
from typing import Any, Iterator

import pytest


BASE_DIR = Path(__file__).resolve().parent

# The settings module reads the environment as it is imported.
os.environ.setdefault('ALLOW_HOST', 'testserver,localhost')
os.environ.setdefault('DEBUG', 'True')
os.environ.setdefault('DB_ENGINE', 'sqlite3')
os.environ.setdefault('DB_NAME', str(BASE_DIR / 'test.sqlite3'))
os.environ.setdefault('EMAIL_BACKEND', 'app.mail.backends.locmem.EmailBackend')
os.environ.setdefault('EMAIL_HOST', 'localhost')
os.environ.setdefault('EMAIL_PORT', '25')
os.environ.setdefault('EMAIL_USE_TLS', 'False')
os.environ.setdefault('EMAIL_HOST_USER', '')
os.environ.setdefault('EMAIL_HOST_PASSWORD', '')
os.environ.setdefault('DEFAULT_FROM_EMAIL', 'info@pythontr.com')
os.environ.setdefault('SITE_URL', 'http://localhost:8000')

from alembic import command  # noqa: E402
from alembic.config import Config  # noqa: E402
from starlette.testclient import TestClient  # noqa: E402

import app.mail  # noqa: E402
from app import db as app_db  # noqa: E402
from app import settings  # noqa: E402
from core.models import Article, Comment, ContentType, Message, \
    PageVisit, Slider, Token, User  # noqa: E402


def use_database(path: Path) -> None:
    """Point the project at a database and build its engine afresh."""
    settings.DATABASES['default']['NAME'] = str(path)
    app_db.dispose_engines()


@pytest.fixture(scope='session')
def template_database(tmp_path_factory: Any) -> Path:
    """A database with the schema and the rows that belong to it."""
    path = tmp_path_factory.mktemp('database') / 'template.sqlite3'
    use_database(path)
    command.upgrade(Config(str(BASE_DIR / 'alembic.ini')), 'head')
    app_db.dispose_engines()
    return path


@pytest.fixture
def database(template_database: Path, tmp_path: Path) -> Iterator[Path]:
    """A database of its own for one test."""
    path = tmp_path / 'test.sqlite3'
    shutil.copy(template_database, path)
    use_database(path)
    yield path
    app_db.dispose_engines()


@pytest.fixture
def session(database: Path) -> Iterator[Any]:
    """A session the test reads and writes rows through."""
    with app_db.new_session() as opened:
        yield opened


@pytest.fixture
def client(database: Path) -> Iterator[TestClient]:
    """A client that drives the application over HTTP."""
    from app.main import create_app

    app.mail.outbox.clear()
    with TestClient(create_app(), base_url='http://testserver',
                    follow_redirects=False) as driver:
        yield driver


@pytest.fixture
def outbox(client: TestClient) -> list[Any]:
    """The messages the application sent."""
    return app.mail.outbox


def make_user(session: Any, email: str = 'user@pythontr.com',
              password: str = 'testpass123', **fields: Any) -> User:
    """Record an account to drive the API as."""
    fields.setdefault('is_active', True)
    return User.create_user(session, email, password, **fields)


@pytest.fixture
def user(session: Any) -> User:
    return make_user(session, 'user@pythontr.com', username='user')


@pytest.fixture
def other_user(session: Any) -> User:
    return make_user(session, 'other@pythontr.com', username='other')


@pytest.fixture
def staff_user(session: Any) -> User:
    return make_user(session, 'staff@pythontr.com', username='staff',
                     is_staff=True)


def make_article(session: Any, title: str = 'Bir yazı',
                 **fields: Any) -> Any:
    """Record an article to read over the API."""
    fields.setdefault('description', 'bla bla')
    fields.setdefault('content', 'bla bla bla')
    return Article(title=title, **fields).save(session)


def make_comment(session: Any, model: Any, obj: Any, **fields: Any) -> Any:
    """Record a comment on an article or on another comment."""
    content_type = ContentType.get_for_model(session, model)
    fields.setdefault('content', 'Bir yorum')
    fields.setdefault('email', 'reader@pythontr.com')
    fields.setdefault('name', 'Reader')
    fields.setdefault('ip', '10.0.0.1')
    fields.setdefault('is_active', True)
    comment = Comment(content_type_id=content_type.id, object_id=obj.id,
                      **fields)
    session.add(comment)
    session.commit()
    return comment


def make_slider(session: Any, title: str = 'Bir afiş', **fields: Any) -> Any:
    """Record a slider to read over the API."""
    fields.setdefault('is_active', True)
    return Slider(title=title, **fields).save(session)


def make_message(session: Any, sender: User, user: User,
                 **fields: Any) -> Any:
    """Record a message between two accounts."""
    fields.setdefault('subject', 'Merhaba')
    fields.setdefault('content', 'Nasılsın?')
    fields.setdefault('ip', '10.0.0.1')
    return Message(sender_id=sender.id, user_id=user.id,
                   **fields).save(session)


def make_visit(session: Any, **fields: Any) -> Any:
    """Record a page visit."""
    fields.setdefault('path', '/python-1')
    fields.setdefault('method', 'GET')
    fields.setdefault('device_type', 'desktop')
    fields.setdefault('ip_address', '10.0.0.1')
    return PageVisit(**fields).save(session)


def authorize(client: TestClient, session: Any, user: User) -> TestClient:
    """Hand a client the token of an account."""
    token, _ = Token.get_or_create(session, user)
    client.headers['Authorization'] = f'Token {token.key}'
    return client
