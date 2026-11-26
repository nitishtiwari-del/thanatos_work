"""The application factory of the site."""
from flask import Flask, json, request
from flask_babel import Babel
from flask_cors import CORS
from flask_login import LoginManager

from app import settings
from app.extensions import db, migrate

babel = Babel()
login_manager = LoginManager()


def create_app(config=None):
    """Return the application of the site, configured by its environment."""
    app = Flask(__name__)
    app.config.update(settings.get_config())
    if config:
        app.config.update(config)

    app.json.sort_keys = False

    db.init_app(app)
    migrate.init_app(app, db)

    babel.init_app(app, locale_selector=_select_locale)
    login_manager.init_app(app)
    _register_user_loader(app, login_manager)
    CORS(app, origins=app.config.get('CORS_ORIGINS', '*'))

    _register_views(app)
    _register_hooks(app)
    _register_error_handlers(app)

    return app


def _select_locale():
    """Return the locale a request is answered in."""
    from app.i18n import current_language

    try:
        return current_language()
    except RuntimeError:
        return 'tr'


def _register_user_loader(app, manager):
    """Answer the user a session cookie names."""

    @manager.user_loader
    def load_user(user_id):
        from core.models import User

        try:
            return User.objects.filter(pk=int(user_id)).first()
        except (TypeError, ValueError):
            return None


def _register_views(app):
    """Add the routes of the API and of the admin pages to the app."""
    from app.urls import register_routes

    register_routes(app)

    from core.admin import register

    register(app)


def _register_hooks(app):
    """Answer every request with the headers a browser asks for."""

    @app.before_request
    def _redirect_to_the_slash_terminated_path():
        """Answer a URL that only lacks its trailing slash with a redirect.

        The paths of the API end in a slash, so a client that drops it is sent
        to the path it meant, its query string kept, without a body.
        """
        from flask import g, request

        g._api_language = None

        if request.path.endswith('/'):
            return None

        target = '{}/'.format(request.path)
        adapter = app.url_map.bind_to_environ(request.environ)
        try:
            adapter.match(target, method=request.method)
        except Exception:
            return None

        if request.query_string:
            target = '{}?{}'.format(target, request.query_string.decode('utf-8'))
        return app.response_class(b'', status=301, headers={'Location': target})

    @app.after_request
    def _security_headers(response):
        from app.i18n import current_language

        response.headers['X-Content-Type-Options'] = 'nosniff'
        response.headers['Referrer-Policy'] = 'same-origin'
        response.headers['Cross-Origin-Opener-Policy'] = 'same-origin'
        response.headers['X-Frame-Options'] = 'DENY'

        try:
            language = current_language()
        except Exception:  # noqa: BLE001  (a page answers in the default language)
            language = app.config.get('LANGUAGE_CODE', 'tr')
        response.headers['Content-Language'] = language

        vary = [value.strip()
                for value in response.headers.get('Vary', '').split(',')
                if value.strip()]
        if 'Accept-Language' not in vary:
            vary.append('Accept-Language')
        response.headers['Vary'] = ', '.join(vary)

        return response


def _register_error_handlers(app):
    """Answer the requests the routing of the application does not know."""

    @app.errorhandler(404)
    def _not_found(error):
        from app.i18n import gettext

        if request.path.startswith('/api'):
            return app.response_class(
                json.dumps({'detail': gettext('Not found.')}, ensure_ascii=False),
                status=404, mimetype='application/json')

        return app.response_class(
            ('<!DOCTYPE html>\n<html lang="tr">\n<head>\n<meta charset="utf-8">'
             '\n<title>404 Not Found</title>\n</head>\n<body>\n'
             '<h1>Not Found</h1>\n<p>The requested URL was not found on this '
             'server.</p>\n</body>\n</html>\n'),
            status=404, mimetype='text/html')

    @app.errorhandler(500)
    def _server_error(error):
        from app.i18n import gettext

        if request.path.startswith('/api'):
            return app.response_class(
                json.dumps({'detail': gettext('A server error occurred.')},
                           ensure_ascii=False),
                status=500, mimetype='application/json')
        return error
