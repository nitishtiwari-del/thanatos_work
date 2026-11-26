"""The fixtures the repository's API tests run against.

The application is driven in process, over its own ASGI interface, with a
database the consolidated Alembic revision builds. The settings the
application reads are chosen before it is imported, the way the retired
stack's own test runner chose them.
"""

import asyncio
import os
import sys
import tempfile

import httpx
import pytest

# The settings read the process arguments, and the test mode is the one the
# retired stack's own test runner selected: no pagination, no captcha.
if 'test' not in sys.argv:
    sys.argv.append('test')

DATABASE_PATH = os.path.join(tempfile.gettempdir(), 'pythontr-tests.sqlite3')

os.environ['DB_ENGINE'] = 'sqlite3'
os.environ['DB_NAME'] = DATABASE_PATH
os.environ['DEBUG'] = 'False'
os.environ.setdefault(
    'EMAIL_BACKEND', 'app.mail.backends.locmem.EmailBackend')
os.environ.setdefault('ALLOW_HOST', 'testserver')


class Transport(httpx.BaseTransport):
    """A synchronous transport speaking to an ASGI application.

    Every request runs the application's own interface, the way a server
    runs it, in an event loop of its own.
    """

    def __init__(self, asgi):
        self.asgi = asgi

    def handle_request(self, request):
        content = request.read()
        scope = {
            'type': 'http',
            'asgi': {'version': '3.0', 'spec_version': '2.1'},
            'http_version': '1.1',
            'method': request.method,
            'scheme': 'http',
            'path': request.url.path,
            'raw_path': request.url.raw_path,
            'query_string': request.url.query,
            'root_path': '',
            'headers': [(name.lower(), value) for name, value
                        in request.headers.raw],
            'client': ('127.0.0.1', 0),
            'server': ('testserver', 80),
        }

        received = {'body': b''}

        async def receive():
            if 'sent' not in received:
                received['sent'] = True
                return {'type': 'http.request', 'body': content,
                        'more_body': False}
            return {'type': 'http.disconnect'}

        sent = []

        async def send(message):
            sent.append(message)

        asyncio.run(self.asgi(scope, receive, send))

        status = 0
        headers = []
        body = b''
        for message in sent:
            if message['type'] == 'http.response.start':
                status = message['status']
                headers = message['headers']
            elif message['type'] == 'http.response.body':
                body += message.get('body', b'')
        return httpx.Response(status, headers=headers, content=body)


def build_database():
    """Replace the test database with one the revision builds."""
    from alembic import command
    from alembic.config import Config
    from app import db

    if os.path.exists(DATABASE_PATH):
        os.remove(DATABASE_PATH)
    db.connections['default'].engine.dispose()
    command.upgrade(Config('alembic.ini'), 'head')


@pytest.fixture
def database():
    """A freshly built database, and a session reading it."""
    build_database()

    from app import db

    session = db.new_session()
    try:
        yield session
    finally:
        session.close()


@pytest.fixture
def client(database):
    """A client speaking to the application over its ASGI interface."""
    from app.main import app

    with httpx.Client(transport=Transport(app),
                      base_url='http://testserver') as http:
        yield http


@pytest.fixture
def create_user(client, database):
    """Register an account through the API it is reached over."""
    from core.models import User

    def create(email='test@hotmail.com', password='123qwe', **fields):
        response = client.post('/api/user/create/', json={
            'email': email, 'password': password,
            'confirm_password': password,
            'username': fields.pop('username', email.split('@')[0]),
            **fields,
        })
        account = database.query(User).filter_by(email=email).one()
        return response, account

    return create


@pytest.fixture
def activate(client, database):
    """Activate an account the way the mailed link activates it."""
    from core.models import ActivationCode

    def activate(account):
        code = database.query(ActivationCode).filter_by(
            user_id=account.pk, is_used=False).one().code
        response = client.get('/api/user/activate/%s/' % str(code))
        database.expire_all()
        return response

    return activate


@pytest.fixture
def log_in(client, create_user, activate):
    """An identified caller: a registered, activated, token carrying one."""
    from core.models import Token

    def log_in(email='test@hotmail.com', password='123qwe', **fields):
        _response, account = create_user(
            email=email, password=password, **fields)
        activate(account)

        response = client.post('/api/user/token/', json={
            'email': email, 'password': password,
        })
        from app import db

        session = db.new_session()
        try:
            key = session.query(Token).filter_by(user_id=account.pk).one().key
        finally:
            session.close()
        return response, account, key

    return log_in


@pytest.fixture
def speak(client, log_in):
    """Speak to the API as an identified caller."""
    _response, _account, key = log_in()

    def speak(method, url, **payload):
        return client.request(method, url, json=payload or None, headers={
            'Authorization': 'Token %s' % key,
        })
    return speak
