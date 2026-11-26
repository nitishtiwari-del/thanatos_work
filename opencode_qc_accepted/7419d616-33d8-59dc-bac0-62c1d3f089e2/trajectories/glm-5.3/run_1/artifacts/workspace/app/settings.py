"""Settings for the app project, read with ``from app import settings``.

The module stays a plain module: values come from the environment and are
consumed directly by the application.
"""

import os
import sys

from dotenv import load_dotenv

load_dotenv()

# Build paths inside the project like this: os.path.join(BASE_DIR, ...)
BASE_DIR = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

SECRET_KEY = 's#kkb7z3ste9!7fo#__7jq*ey5+ro_$ho83b=4@ziw&!9=_h86'

DEBUG = os.environ.get('DEBUG', '').lower() == 'true'

ALLOWED_HOSTS = os.environ.get('ALLOW_HOST', '').split(',')

LANGUAGE_CODE = 'tr'

LANGUAGES = [
    ('tr', 'turkish'),
    ('en', 'english'),
]

LOCALE_PATHS = [
    os.path.join(BASE_DIR, 'locale'),
]

# The API keeps the retired framework's configuration: pagination is only
# configured when the process is not running the test suite, and the same
# condition switches the captcha field off, as does DEBUG.
API = {
    'DEFAULT_AUTHENTICATION_CLASSES': [
        'app.authentication.CookieTokenAuthentication',
        'app.authentication.TokenAuthentication',
    ],
}

if 'test' not in sys.argv:
    API['DEFAULT_PAGINATION_CLASS'] = 'core.pagination.CustomPagination'
    API['PAGE_SIZE'] = 27

TOKEN_EXPIRED_AFTER_SECONDS = 86400

MIDDLEWARE = [
    'app.middleware.SecurityHeadersMiddleware',
    'app.middleware.HostMiddleware',
    'app.middleware.CommonMiddleware',
    'app.middleware.XFrameOptionsMiddleware',
    'app.middleware.LocaleMiddleware',
]

DATABASES = {
    'default': {
        'ENGINE': os.environ.get('DB_ENGINE'),
        'HOST': os.environ.get('DB_HOST'),
        'PORT': os.environ.get('DB_PORT'),
        'NAME': os.environ.get('DB_NAME'),
        'USER': os.environ.get('DB_USER'),
        'PASSWORD': os.environ.get('DB_PASS'),
    }
}

SITE_URL = os.environ.get('SITE_URL', 'http://localhost:8000')

EMAIL_BACKEND = os.environ.get(
    'EMAIL_BACKEND', 'app.mail.backends.smtp.EmailBackend'
)
EMAIL_HOST = os.environ.get('EMAIL_HOST')
EMAIL_PORT = int(os.environ.get('EMAIL_PORT', 25))
EMAIL_USE_TLS = os.environ.get('EMAIL_USE_TLS', '').lower() == 'true'
EMAIL_HOST_USER = os.environ.get('EMAIL_HOST_USER')
EMAIL_HOST_PASSWORD = os.environ.get('EMAIL_HOST_PASSWORD')
EMAIL_SSL_CERTFILE = os.environ.get('EMAIL_SSL_CERTFILE')
EMAIL_SSL_KEYFILE = os.environ.get('EMAIL_SSL_KEYFILE')
DEFAULT_FROM_EMAIL = os.environ.get('DEFAULT_FROM_EMAIL')

AUTH_PASSWORD_VALIDATORS = [
    {'NAME': 'app.validators.UserAttributeSimilarityValidator'},
    {'NAME': 'app.validators.MinimumLengthValidator'},
    {'NAME': 'app.validators.CommonPasswordValidator'},
    {'NAME': 'app.validators.NumericPasswordValidator'},
]

TIME_ZONE = 'UTC'
USE_TZ = True

STATIC_URL = '/static/'

STATICFILES_DIRS = (
    os.path.join(BASE_DIR, 'static'),
)

AVATAR_ROOT = 'static/avatar/'
ARTICLE_ROOT = 'static/article/'
IMAGE_ROOT = 'static/img/'

APLICATION_NAME = 'app'
AUTH_USER_MODEL = 'core.User'

APPEND_SLASH = True

X_FRAME_OPTIONS = 'DENY'
