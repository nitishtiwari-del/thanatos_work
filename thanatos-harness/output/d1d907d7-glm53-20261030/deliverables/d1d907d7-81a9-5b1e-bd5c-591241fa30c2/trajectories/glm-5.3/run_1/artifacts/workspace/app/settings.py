"""Application configuration.

Reads the environment variables the project has always read (``ALLOW_HOST``,
``DEBUG``, ``DB_*``, ``EMAIL_*`` and ``DEFAULT_FROM_EMAIL``) and turns them into
the Flask configuration object used to create the application.
"""
import os

from dotenv import load_dotenv

BASE_DIR = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

load_dotenv(os.path.join(BASE_DIR, '.env'))

#: Translations of the Django database engines used by the project into the
#: SQLAlchemy dialects.
DIALECTS = {
    'postgresql': 'postgresql+psycopg2',
    'postgresql_psycopg2': 'postgresql+psycopg2',
    'postgis': 'postgresql+psycopg2',
    'sqlite': 'sqlite',
    'sqlite3': 'sqlite',
    'mysql': 'mysql+pymysql',
    'mariadb': 'mysql+pymysql',
}

#: Translations of the Django email backend paths into the short names used by
#: :mod:`app.mail`.
MAIL_BACKENDS = {
    'django.core.mail.backends.smtp.EmailBackend': 'smtp',
    'django.core.mail.backends.console.EmailBackend': 'console',
    'django.core.mail.backends.locmem.EmailBackend': 'locmem',
    'django.core.mail.backends.dummy.EmailBackend': 'dummy',
    'app.custom_email_backend.CustomEmailBackend': 'app.custom_email_backend.CustomEmailBackend',
    'smtp': 'smtp',
    'console': 'console',
    'locmem': 'locmem',
    'dummy': 'dummy',
}

TESTING = os.environ.get('FLASK_TESTING', '').lower() == 'true'


def _engine_name(raw):
    """Return the SQLAlchemy dialect name for a configured ``DB_ENGINE``."""
    if not raw:
        return 'postgresql+psycopg2'
    engine = raw.strip()
    if engine.startswith('django.db.backends.'):
        engine = engine[len('django.db.backends.'):]
    return DIALECTS.get(engine, engine)


def _bool(raw, default=False):
    if raw is None or raw == '':
        return default
    return str(raw).strip().lower() in ('1', 'true', 'yes', 'on')


def _password(value):
    return '' if value is None else str(value)


def _database_url():
    engine = _engine_name(os.environ.get('DB_ENGINE'))
    name = os.environ.get('DB_NAME')
    host = os.environ.get('DB_HOST')
    user = os.environ.get('DB_USER')
    password = _password(os.environ.get('DB_PASS'))

    if engine.startswith('sqlite'):
        if not name:
            return 'sqlite://'
        return 'sqlite:///{}'.format(name)

    auth = user or ''
    if password:
        auth = '{}:{}'.format(auth, password)
    if auth:
        auth = '{}@'.format(auth)
    return '{}://{}{}/{}'.format(engine, auth, host or 'localhost', name or '')


def _mail_backend():
    raw = os.environ.get('EMAIL_BACKEND', 'smtp')
    raw = raw.strip().strip("'\"")
    return MAIL_BACKENDS.get(raw, raw)


def get_config():
    """Return the configuration mapping for :func:`app.create_app`."""
    testing = TESTING

    config = {
        'BASE_DIR': BASE_DIR,
        'TESTING': testing,
        'DEBUG': _bool(os.environ.get('DEBUG'), False) and not testing,
        'SECRET_KEY': os.environ.get('SECRET_KEY', 's#kkb7z3ste9!7fo#__7jq*ey5+ro_$ho83b=4@ziw&!9=_h86'),
        'ALLOWED_HOSTS': [
            host.strip() for host in (os.environ.get('ALLOW_HOST') or 'localhost,127.0.0.1').split(',')
            if host.strip()
        ],
        'SQLALCHEMY_DATABASE_URI': 'sqlite://' if testing else _database_url(),
        'SQLALCHEMY_TRACK_MODIFICATIONS': False,
        'SQLALCHEMY_ECHO': False,
        # Pagination
        'PAGE_SIZE': 27,
        'REST_FRAMEWORK': {
            'PAGE_SIZE': 27,
        },
        'DEFAULT_PAGINATION': None,
        # Mail
        'MAIL_BACKEND': _mail_backend(),
        'MAIL_SERVER': os.environ.get('EMAIL_HOST', 'localhost'),
        'MAIL_PORT': int(os.environ.get('EMAIL_PORT', 25)),
        'MAIL_USERNAME': os.environ.get('EMAIL_HOST_USER'),
        'MAIL_PASSWORD': _password(os.environ.get('EMAIL_HOST_PASSWORD')),
        'MAIL_USE_TLS': _bool(os.environ.get('EMAIL_USE_TLS'), False),
        'MAIL_TIMEOUT': None,
        'DEFAULT_FROM_EMAIL': os.environ.get('DEFAULT_FROM_EMAIL', 'webmaster@localhost'),
        # Misc
        'SITE_URL': os.environ.get('SITE_URL', 'http://localhost:8000'),
        'LANGUAGE_CODE': 'tr',
        'LANGUAGES': ['tr', 'en'],
        'BABEL_DEFAULT_LOCALE': 'tr',
        'BABEL_DEFAULT_TIMEZONE': 'UTC',
        'TOKEN_EXPIRED_AFTER_SECONDS': 86400,
        'RECAPTCHA_URL': 'https://www.google.com/recaptcha/api/siteverify',
        'RECAPTCHA_SITE_KEY': os.environ.get('RECAPTCHA_SITE_KEY'),
        'RECAPTCHA_SECRET_KEY': os.environ.get('RECAPTCHA_SECRET_KEY'),
        'AVATAR_ROOT': 'static/avatar/',
        'ARTICLE_ROOT': 'static/article/',
        'IMAGE_ROOT': 'static/img/',
        'APLICATION_NAME': 'app',
        'AUTH_USER_MODEL': 'core.User',
        'MAX_CONTENT_LENGTH': None,
        'JSON_SORT_KEYS': False,
        'SESSION_COOKIE_NAME': 'session',
        'SERVER_NAME': None,
        'PREFERRED_URL_SCHEME': 'http',
    }

    if testing:
        config['SQLALCHEMY_DATABASE_URI'] = 'sqlite://'
        config['EMAIL_BACKEND'] = 'locmem'
        config['MAIL_BACKEND'] = 'locmem'

    return config
