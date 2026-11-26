"""The clients and the assertions the tests of the API are run with."""
import json
import unittest
import urllib.parse

from werkzeug.test import encode_multipart

#: The format a client sends a dictionary in, when the caller does not say.
MULTIPART_CONTENT = 'multipart/form-data'


class ResponseWrapper:
    """The response of a request, its parsed body above its payload."""

    def __init__(self, response):
        self._response = response

    @property
    def status_code(self):
        """Return the status code of the response."""
        return self._response.status_code

    @property
    def headers(self):
        """Return the headers of the response."""
        return self._response.headers

    @property
    def content(self):
        """Return the body of the response."""
        return self._response.data

    @property
    def text(self):
        """Return the body of the response as text."""
        return self._response.get_data(as_text=True)

    @property
    def data(self):
        """Return the parsed body of the response."""
        content_type = self._response.content_type or ''
        if content_type.split(';')[0].strip() in (
                'application/json', 'text/json', 'application/x-json'):
            try:
                return json.loads(self._response.get_data(as_text=True))
            except ValueError:
                return self.text
        return self.text

    def json(self):
        """Return the parsed body of the response."""
        return self.data

    def __getattr__(self, name):
        return getattr(self._response, name)

    def __getitem__(self, header):
        return self._response.headers[header]

    def __contains__(self, header):
        return header in self._response.headers

    def __repr__(self):
        return '<Response {}>'.format(self._response.status_code)


def _application(app):
    """Return the application a client sends its requests to.

    A client built inside a request or with an application context around it
    answers the application the site is running, the way the tests of the
    project built their clients before.
    """
    if app is not None:
        return app
    from flask import current_app
    try:
        return current_app._get_current_object()
    except RuntimeError:
        return None


class Client:
    """Sends requests to the application, like a browser would."""

    def __init__(self, app=None, **kwargs):
        self.app = _application(app)
        self._client = self.app.test_client() if self.app is not None else None
        self._credentials = {}
        self._login = None

    @property
    def client(self):
        """Return the test client the requests are sent with."""
        if self._client is None and self.app is not None:
            self._client = self.app.test_client()
        return self._client

    def force_login(self, user):
        """Sign a user in, as a browser that logged in would."""
        if user is None:
            self.logout()
            return
        self._login = user
        with self.client.session_transaction() as session:
            session['_user_id'] = str(getattr(user, 'pk', user.id))

    def login(self, **credentials):
        """Sign a user in with the credentials the site asks for."""
        raise NotImplementedError('The site answers to tokens only.')

    def logout(self):
        """Sign the user out."""
        self._login = None
        with self.client.session_transaction() as session:
            session.clear()

    def credentials(self, **kwargs):
        """Store the headers the following requests are sent with."""
        self._credentials.update(kwargs)

    def open(self, path, method='GET', data=None, headers=None,
             content_type=None, environ_overrides=None, **kwargs):
        """Send a single request."""
        request_headers = dict(self._credentials)
        if headers:
            request_headers.update(headers)

        query = ''
        if method in ('GET', 'HEAD') and data and isinstance(data, dict) \
                and content_type is None:
            query = '?{}'.format(urllib.parse.urlencode(
                _wire(data), doseq=True))
            data = None

        response = self.client.open(
            '{}{}'.format(path, query),
            method=method,
            data=data,
            headers=request_headers,
            content_type=content_type,
            environ_overrides=environ_overrides,
            **kwargs)
        return ResponseWrapper(response)

    def get(self, path, data=None, **kwargs):
        """Send a GET request."""
        return self.open(path, method='GET', data=data, **kwargs)

    def post(self, path, data=None, **kwargs):
        """Send a POST request."""
        return self.open(path, method='POST', data=data, **kwargs)

    def put(self, path, data=None, **kwargs):
        """Send a PUT request."""
        return self.open(path, method='PUT', data=data, **kwargs)

    def patch(self, path, data=None, **kwargs):
        """Send a PATCH request."""
        return self.open(path, method='PATCH', data=data, **kwargs)

    def delete(self, path, data=None, **kwargs):
        """Send a DELETE request."""
        return self.open(path, method='DELETE', data=data, **kwargs)

    def head(self, path, data=None, **kwargs):
        """Send a HEAD request."""
        return self.open(path, method='HEAD', data=data, **kwargs)

    def options(self, path, data=None, **kwargs):
        """Send an OPTIONS request."""
        return self.open(path, method='OPTIONS', data=data, **kwargs)

    def generic(self, method, path, data=None, **kwargs):
        """Send a request of a method the client has no method for."""
        return self.open(path, method=method, data=data, **kwargs)


class APIClient(Client):
    """Sends requests to the API, as a client of the site would."""

    def __init__(self, app=None, enforce_csrf_checks=False, **kwargs):
        super().__init__(app, **kwargs)
        self.enforce_csrf_checks = enforce_csrf_checks
        self._forced = None
        self._forced_token = None


    def force_authenticate(self, user=None, token=None):
        """Authenticate the following requests as a user."""
        self._forced = user
        self._forced_token = token

    def credentials(self, **kwargs):
        """Store the headers the following requests are sent with."""
        super().credentials(**kwargs)

    def open(self, path, method='GET', data=None, headers=None,
             content_type=None, environ_overrides=None, **kwargs):
        """Send a single request, authenticated as the forced user."""
        overrides = dict(environ_overrides or {})
        if self._forced is not None or self._forced_token is not None:
            overrides['_force_auth'] = True
            overrides['_force_auth_user'] = self._forced
            overrides['_force_auth_token'] = self._forced_token

        return super().open(path, method=method, data=data, headers=headers,
                            content_type=content_type,
                            environ_overrides=overrides, **kwargs)

    def encode(self, data, format=None):
        """Return the body and the content type a request is sent with."""
        if data is None or isinstance(data, (str, bytes)):
            return data, None

        if format == 'json':
            return json.dumps(data), 'application/json'

        if format in (None, 'multipart'):
            boundary, body = encode_multipart(
                _wire_files(data), boundary=_BOUNDARY)
            return body, 'multipart/form-data; boundary={}'.format(boundary)

        if format == 'form':
            return urllib.parse.urlencode(_wire(data), doseq=True), \
                'application/x-www-form-urlencoded'

        return data, None

    def post(self, path, data=None, format=None, content_type=None, **kwargs):
        """Send a POST request, a dictionary as a form by default."""
        encoded, default_type = self.encode(data, format)
        return self.open(path, method='POST', data=encoded,
                         content_type=content_type or default_type, **kwargs)

    def put(self, path, data=None, format=None, content_type=None, **kwargs):
        """Send a PUT request, a dictionary as a form by default."""
        encoded, default_type = self.encode(data, format)
        return self.open(path, method='PUT', data=encoded,
                         content_type=content_type or default_type, **kwargs)

    def patch(self, path, data=None, format=None, content_type=None, **kwargs):
        """Send a PATCH request, a dictionary as a form by default."""
        encoded, default_type = self.encode(data, format)
        return self.open(path, method='PATCH', data=encoded,
                         content_type=content_type or default_type, **kwargs)


_BOUNDARY = 'BoUnDaRyStRiNg'


def _wire(data):
    """Return the pairs a dictionary is sent as, its values as strings."""
    pairs = []
    for key, value in data.items():
        if isinstance(value, (list, tuple)):
            for item in value:
                pairs.append((key, _wire_value(item)))
        else:
            pairs.append((key, _wire_value(value)))
    return pairs


def _wire_value(value):
    """Return the string a single value is sent as."""
    if isinstance(value, bool):
        return 'true' if value else 'false'
    if value is None:
        return ''
    return str(value)


def _wire_files(data):
    """Return the pairs of a dictionary, keeping the files it carries."""
    if not isinstance(data, dict):
        return data
    pairs = {}
    for key, value in data.items():
        if isinstance(value, (list, tuple)):
            pairs[key] = [_wire_value(item) for item in value]
        elif hasattr(value, 'read'):
            pairs[key] = value
        else:
            pairs[key] = _wire_value(value)
    return pairs


class TestCase(unittest.TestCase):
    """The case every test of the API is written in."""

    def assertContains(self, response, text, status_code=200, msg_prefix=''):
        """Assert that a response carries a text and a status code."""
        if response.status_code != status_code:
            self.fail(self._formatMessage(
                msg_prefix, 'Expected status {}, got {}: {}'.format(
                    status_code, response.status_code, response.content[:500])))

        if hasattr(response, 'content'):
            content = response.content
        else:
            content = response.get_data() if hasattr(response, 'get_data') \
                else response

        if isinstance(content, bytes):
            content = content.decode('utf-8', 'replace')
        if str(text) not in content:
            self.fail(self._formatMessage(
                msg_prefix, 'Could not find {!r} in the response'.format(text)))
        return True
