"""Content negotiation: which renderer and parser handle a request."""


def parse_header_parameters(header):
    """Split a media type header into its type and parameters."""
    if not header:
        return '', {}
    parts = header.split(';')
    base_type = parts[0].strip()
    params = {}
    for param in parts[1:]:
        key, _, value = param.partition('=')
        key = key.strip().lower()
        value = value.strip()
        if key and key != 'q':
            params[key] = value
    return base_type, params


class MediaType:
    """A media type of a header, with its parameters."""

    def __init__(self, media_type):
        self.orig = media_type or ''
        self.full_type, self.params = parse_header_parameters(self.orig)
        self.main_type, _, self.sub_type = self.full_type.partition('/')

    def match(self, other):
        """Return ``True`` when this type satisfies ``other``."""
        if self.main_type != '*' and other.main_type != '*' \
                and other.main_type != self.main_type:
            return False
        if self.sub_type != '*' and other.sub_type != '*' \
                and other.sub_type != self.sub_type:
            return False
        return True

    @property
    def precedence(self):
        """Return how specific the media type is, from 0 to 3."""
        if self.main_type == '*':
            return 0
        if self.sub_type == '*':
            return 1
        if not self.params:
            return 2
        return 3

    def __str__(self):
        ret = '{}/{}'.format(self.main_type, self.sub_type)
        for key, value in self.params.items():
            ret += '; {}={}'.format(key, value)
        return ret


def media_type_matches(left, right):
    """Return ``True`` when the renderer type ``left`` matches ``right``."""
    return MediaType(left).match(MediaType(right))


def order_by_precedence(media_types):
    """Return the media types as sets, most specific first."""
    buckets = [set(), set(), set(), set()]
    for media_type in media_types:
        buckets[3 - MediaType(media_type).precedence].add(media_type)
    return [group for group in buckets if group]


class BaseContentNegotiation:
    def select_parser(self, request, parsers):
        raise NotImplementedError('select_parser() must be implemented')

    def select_renderer(self, request, renderers, format_suffix=None):
        raise NotImplementedError('select_renderer() must be implemented')


class DefaultContentNegotiation(BaseContentNegotiation):
    """Selects a renderer from the Accept header and a parser from the body."""

    format_query_param = 'format'

    def select_parser(self, request, parsers):
        """Return the parser that can read the body of the request."""
        media_type = request.content_type
        for parser in parsers:
            if media_type_matches(parser.media_type, media_type):
                return parser
        return None

    def select_renderer(self, request, renderers, format_suffix=None):
        """Return the renderer that answers the request, and its media type."""
        accepted_format = format_suffix or request.query_params.get(
            self.format_query_param)

        if accepted_format:
            renderers = self.filter_renderers(renderers, accepted_format)

        accepts = self.get_accept_list(request)

        for group in order_by_precedence(accepts):
            for renderer in renderers:
                for media_type in group:
                    if media_type_matches(renderer.media_type, media_type):
                        accepted = MediaType(media_type)
                        if MediaType(renderer.media_type).precedence > accepted.precedence:
                            full = ';'.join(
                                [renderer.media_type] +
                                ['{}={}'.format(key, value)
                                 for key, value in accepted.params.items()])
                            return renderer, full
                        return renderer, media_type

        from app.api.exceptions import NotAcceptable

        raise NotAcceptable(available_renderers=renderers)

    def filter_renderers(self, renderers, accepted_format):
        """Keep the renderers whose format the client asked for."""
        renderers = [renderer for renderer in renderers
                     if renderer.format == accepted_format]
        if not renderers:
            from app.api.exceptions import NotFound

            raise NotFound()
        return renderers

    def get_accept_list(self, request):
        """Return the media types the client accepts."""
        header = request.META.get('HTTP_ACCEPT', '*/*')
        return [token.strip() for token in header.split(',')]
