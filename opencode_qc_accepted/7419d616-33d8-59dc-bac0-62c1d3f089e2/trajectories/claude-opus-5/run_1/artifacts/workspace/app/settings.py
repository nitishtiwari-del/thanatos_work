"""Settings for the app project.

A plain module, read with ``from app import settings``.
"""

import os
import sys

from dotenv import load_dotenv


load_dotenv()

# Build paths inside the project like this: os.path.join(BASE_DIR, ...)
BASE_DIR = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


# SECURITY WARNING: keep the secret key used in production secret!  A
# deployment hands its own in through the environment.
SECRET_KEY = os.environ.get(
    'SECRET_KEY', 's#kkb7z3ste9!7fo#__7jq*ey5+ro_$ho83b=4@ziw&!9=_h86')

# SECURITY WARNING: don't run with debug turned on in production!
DEBUG = os.environ.get('DEBUG', '').lower() == 'true'

ALLOWED_HOSTS = os.environ.get('ALLOW_HOST').split(',')

LANGUAGE_CODE = 'tr'

LANGUAGES = [
    ('tr', 'turkish'),
    ('en', 'english'),
]

LOCALE_PATHS = [
    os.path.join(BASE_DIR, 'locale'),
]

API = {
    'DEFAULT_AUTHENTICATION_CLASSES': [
        'app.authentication.CookieTokenAuthentication',
        'app.authentication.TokenAuthentication',
    ],
}

TOKEN_EXPIRED_AFTER_SECONDS = 86400

if 'test' not in sys.argv:
    API['DEFAULT_PAGINATION_CLASS'] = 'core.pagination.CustomPagination'
    API['PAGE_SIZE'] = 27

RECAPTCHA_URL = 'https://www.google.com/recaptcha/api/siteverify'
RECAPTCHA_SITE_KEY = os.environ.get('RECAPTCHA_SITE_KEY')
RECAPTCHA_SECRET_KEY = os.environ.get('RECAPTCHA_SECRET_KEY')

# Listed from the outermost layer to the innermost one.
MIDDLEWARE = [
    'app.middleware.SecurityMiddleware',
    'app.middleware.CommonMiddleware',
    'app.middleware.CsrfViewMiddleware',
    'app.middleware.XFrameOptionsMiddleware',
    'app.middleware.LocaleMiddleware',
]

ROOT_ROUTES = 'app.routing'

ASGI_APPLICATION = 'app.main.application'


# Database
#
# ENGINE accepts a SQLAlchemy dialect ("postgresql+psycopg2", "sqlite") as
# well as the backend path the retired stack was configured with.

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

# EMAIL_BACKEND is a dotted path to a class in app.mail.backends; a backend
# path of the retired stack is read as its app.mail counterpart.
EMAIL_BACKEND = os.environ.get('EMAIL_BACKEND',
                               'app.mail.backends.smtp.EmailBackend').replace(
    'django.core.mail.backends.', 'app.mail.backends.')
EMAIL_HOST = os.environ.get('EMAIL_HOST')
EMAIL_PORT = int(os.environ.get('EMAIL_PORT', 25))
EMAIL_USE_TLS = os.environ.get('EMAIL_USE_TLS').lower() == 'true'
EMAIL_HOST_USER = os.environ.get('EMAIL_HOST_USER')
EMAIL_HOST_PASSWORD = os.environ.get('EMAIL_HOST_PASSWORD')
DEFAULT_FROM_EMAIL = os.environ.get('DEFAULT_FROM_EMAIL')


# Password validation

AUTH_PASSWORD_VALIDATORS = [
    {
        'NAME': 'app.validators.UserAttributeSimilarityValidator',
    },
    {
        'NAME': 'app.validators.MinimumLengthValidator',
    },
    {
        'NAME': 'app.validators.CommonPasswordValidator',
    },
    {
        'NAME': 'app.validators.NumericPasswordValidator',
    },
]

PASSWORD_RESET_TIMEOUT = 259200


# Internationalization

TIME_ZONE = 'UTC'

USE_I18N = True

USE_TZ = True


# Static files (CSS, JavaScript, Images)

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

SECURE_REFERRER_POLICY = 'same-origin'

SECURE_CROSS_ORIGIN_OPENER_POLICY = 'same-origin'

SECURE_CONTENT_TYPE_NOSNIFF = True

CSRF_COOKIE_NAME = 'csrftoken'
