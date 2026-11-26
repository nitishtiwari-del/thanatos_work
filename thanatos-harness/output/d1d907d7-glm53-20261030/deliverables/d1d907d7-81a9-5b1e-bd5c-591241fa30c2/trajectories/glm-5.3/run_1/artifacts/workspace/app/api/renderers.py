"""Renderers turn the data of a view into the body of a response."""
import json


class BaseRenderer:
    """Base of every renderer, subclasses set :attr:`media_type`."""

    media_type = None
    format = None
    charset = 'utf-8'
    render_style = 'text'

    def render(self, data, accepted_media_type=None, renderer_context=None):
        raise NotImplementedError('render() must be implemented')


class JSONRenderer(BaseRenderer):
    """Renders the data as JSON, compact unless the client asks for indent."""

    media_type = 'application/json'
    format = 'json'
    charset = None
    ensure_ascii = False

    def get_indent(self, accepted_media_type, renderer_context):
        """Return the pretty print width of the accepted media type."""
        if not accepted_media_type:
            return renderer_context.get('indent')
        params = accepted_media_type.split(';')[1:]
        for param in params:
            key, _, value = param.partition('=')
            if key.strip().lower() != 'indent':
                continue
            try:
                indent = int(value.strip())
            except (TypeError, ValueError):
                continue
            return min(max(indent, 0), 8) or None
        return renderer_context.get('indent')

    def render(self, data, accepted_media_type=None, renderer_context=None):
        renderer_context = renderer_context or {}
        if data is None:
            return b''

        indent = self.get_indent(accepted_media_type, renderer_context)
        separators = (',', ': ') if indent else (',', ':')
        ret = json.dumps(data, ensure_ascii=self.ensure_ascii, indent=indent,
                         separators=separators, default=str)
        return ret.encode('utf-8')


class TemplateHTMLRenderer(BaseRenderer):
    """Renders the data as the HTML page the browsable API used to."""

    media_type = 'text/html'
    format = 'html'
    charset = 'utf-8'

    def render(self, data, accepted_media_type=None, renderer_context=None):
        renderer_context = renderer_context or {}
        if data is None:
            return b''

        body = json.dumps(data, ensure_ascii=False, indent=2, default=str)
        title = renderer_context.get('view_name', 'Django REST framework')
        page = (
            '<!DOCTYPE html>\n<html>\n<head>\n<meta charset="utf-8">\n'
            '<title>{title}</title>\n</head>\n<body>\n'
            '<div class="container">\n<pre>{body}</pre>\n</div>\n'
            '</body>\n</html>\n'
        ).format(title=title, body=body.replace('&', '&amp;').replace('<', '&lt;'))
        return page.encode('utf-8')
