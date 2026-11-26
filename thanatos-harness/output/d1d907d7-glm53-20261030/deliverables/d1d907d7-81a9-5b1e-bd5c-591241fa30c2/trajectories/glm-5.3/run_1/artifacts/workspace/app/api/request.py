"""The request object the views work with, wrapping Flask's request."""
from app.api.datastructures import MultiValueDict
from app.api.exceptions import ParseError, UnsupportedMediaType
from app.api.parsers import FormParser, JSONParser

FORM_MEDIA_TYPES = ('application/x-www-form-urlencoded', 'multipart/form-data')


def is_form_media_type(media_type):
    """Return ``True`` when the media type carries a form."""
    if not media_type:
        return False
    return media_type.split(';')[0].strip() in FORM_MEDIA_TYPES


def is_json_media_type(media_type):
    """Return ``True`` when the media type carries JSON, whatever its charset."""
    if not media_type:
        return False
    base = media_type.split(';')[0].strip()
    if base in ('application/json', 'text/json', 'application/x-json'):
        return True
    return base.endswith('+json')


class Request:
    """Wraps a Flask request, parsing its body and authenticating it."""

    def __init__(self, request, parsers=None, authenticators=None,
                 negotiator=None, parser_context=None):
        self._request = request
        self.parsers = parsers or ()
        self.authenticators = authenticators or ()
        self.negotiator = negotiator
        self.parser_context = parser_context or {}
        self.parser_context.setdefault('request', self)
        self._data = None
        self._files = None
        self._full_data = None
        self._user = None
        self._auth = None
        self._authenticator = None
        self._did_authenticate = False
        self._method = None

    # Plain HTTP
    @property
    def method(self):
        return self._method if self._method is not None else self._request.method

    @method.setter
    def method(self, value):
        self._method = value

    @property
    def path(self):
        return self._request.path

    @property
    def full_path(self):
        return self._request.full_path

    @property
    def url(self):
        return self._request.url

    @property
    def base_url(self):
        return self._request.base_url

    @property
    def encoding(self):
        return 'utf-8'

    @property
    def content_type(self):
        return self._request.content_type

    @property
    def content_length(self):
        return self._request.content_length

    @property
    def body(self):
        return self._request.get_data()

    @property
    def stream(self):
        return self.body

    @property
    def headers(self):
        return self._request.headers

    @property
    def cookies(self):
        return self._request.cookies

    @property
    def COOKIES(self):
        return self._request.cookies

    @property
    def META(self):
        meta = dict(self._request.environ)
        meta['CONTENT_TYPE'] = self.content_type or ''
        meta.setdefault('CONTENT_LENGTH', str(self.content_length or ''))
        meta['QUERY_STRING'] = self._request.query_string.decode('utf-8')
        meta['REQUEST_METHOD'] = self.method
        return meta

    @property
    def scheme(self):
        return self._request.scheme

    @property
    def host(self):
        return self._request.host

    @property
    def is_secure(self):
        return self._request.is_secure

    @property
    def remote_addr(self):
        return self._request.remote_addr

    @property
    def args(self):
        return self._request.args

    @property
    def query_params(self):
        return self._request.args

    @property
    def GET(self):
        return self._request.args

    @property
    def successful_authenticator(self):
        self._authenticate()
        return self._authenticator

    # Body
    @property
    def data(self):
        """Return the parsed body of the request."""
        if self._full_data is None:
            self._load_data_and_files()
        return self._full_data

    @property
    def files(self):
        """Return the files of a multipart body."""
        if self._files is None:
            self._load_data_and_files()
        return self._files

    @property
    def FILES(self):
        return self.files

    @property
    def POST(self):
        return self.data if is_form_media_type(self.content_type) \
            else MultiValueDict()

    def _load_data_and_files(self):
        data, files = self._parse()
        self._data, self._files = data, files
        if files:
            merged = data.copy() if isinstance(data, MultiValueDict) \
                else MultiValueDict(list(data.items()) if hasattr(data, 'items') else [])
            for key in files:
                merged.setlist(key, files.getlist(key))
            self._full_data = merged
        else:
            self._full_data = data

    def _parse(self):
        media_type = self.content_type
        body = self.body

        if not body:
            return MultiValueDict(), MultiValueDict()

        if is_json_media_type(media_type):
            parser = JSONParser()
            try:
                return parser.parse(body.decode('utf-8')), MultiValueDict()
            except UnicodeDecodeError as exc:
                raise ParseError('JSON parse error - {}'.format(exc))

        if media_type and media_type.split(';')[0].strip() == \
                'application/x-www-form-urlencoded':
            parser = FormParser()
            return parser.parse(self._request.form), MultiValueDict()

        if media_type and media_type.split(';')[0].strip() == 'multipart/form-data':
            data = MultiValueDict([
                (key, self._request.form.getlist(key))
                for key in self._request.form
            ])
            files = MultiValueDict([
                (key, self._request.files.getlist(key))
                for key in self._request.files
            ])
            return data, files

        raise UnsupportedMediaType(media_type)

    # Authentication
    @property
    def user(self):
        self._authenticate()
        return self._user

    @user.setter
    def user(self, value):
        self._user = value
        self._did_authenticate = True

    @property
    def auth(self):
        self._authenticate()
        return self._auth

    @auth.setter
    def auth(self, value):
        self._auth = value
        self._did_authenticate = True

    def force_authenticate(self, user=None, token=None):
        """Authenticate the request as ``user``, bypassing the authenticators."""
        self._user = user
        self._auth = token
        self._authenticator = _ForcedAuthentication(user, token)
        self._did_authenticate = True

    def _authenticate(self):
        if self._did_authenticate:
            return

        environ = getattr(self._request, 'environ', {}) or {}
        if environ.get('_force_auth'):
            self._user = environ.get('_force_auth_user')
            self._auth = environ.get('_force_auth_token')
            self._authenticator = _ForcedAuthentication(self._user, self._auth)
            self._did_authenticate = True
            return

        self._did_authenticate = True
        for authenticator in self.authenticators:
            result = authenticator.authenticate(self)

            if result is not None:
                self._user, self._auth = result
                self._authenticator = authenticator
                return

        self._not_authenticated()

    def _not_authenticated(self):
        """Set the user of a request nobody authenticated."""
        from app.api.authentication import AnonymousUser

        self._user = AnonymousUser()
        self._auth = None
        self._authenticator = None

    def __getattr__(self, name):
        return getattr(self._request, name)


class _ForcedAuthentication:
    """An authenticator that always authenticates a request."""

    def __init__(self, user, token):
        self.user = user
        self.token = token

    def authenticate(self, request):
        return self.user, self.token


request_class = Request
