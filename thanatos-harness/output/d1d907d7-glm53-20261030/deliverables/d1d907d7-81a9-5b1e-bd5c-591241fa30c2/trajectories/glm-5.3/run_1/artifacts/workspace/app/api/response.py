"""The response object the views return."""
import http.client


class Response:
    """An HTTP response whose body is rendered from data.

    The renderer is normally chosen by the view the response is returned
    from, which sets :attr:`accepted_renderer`,
    :attr:`accepted_media_type` and :attr:`renderer_context`.
    """

    def __init__(self, data=None, status=200, headers=None, content_type=None):
        self.data = data
        self.status_code = status
        self.content_type = content_type
        self.headers = {}
        self.exception = False
        self.accepted_renderer = None
        self.accepted_media_type = None
        self.renderer_context = {}
        self.raw = None

        if headers:
            for name, value in headers.items():
                self.headers[name] = value

    def __getitem__(self, header):
        return self.headers[header]

    def __setitem__(self, header, value):
        self.headers[header] = value

    def __contains__(self, header):
        return header in self.headers

    @property
    def rendered_content(self):
        """Return the body of the response, rendered."""
        renderer = self.accepted_renderer
        accepted_media_type = self.accepted_media_type or renderer.media_type
        context = dict(self.renderer_context or {})
        context['response'] = self

        content_type = self.content_type
        if content_type is None and renderer.charset is not None:
            content_type = '{}; charset={}'.format(
                renderer.media_type, renderer.charset)
        elif content_type is None:
            content_type = renderer.media_type
        self.headers['Content-Type'] = content_type

        rendered = renderer.render(self.data, accepted_media_type, context)
        if isinstance(rendered, str):
            rendered = rendered.encode(renderer.charset or 'utf-8')
        if not rendered:
            self.headers.pop('Content-Type', None)

        return rendered

    @property
    def status_text(self):
        """Return the reason phrase of the status code."""
        return http.client.responses.get(self.status_code, '')

    def build(self, empty_body=False):
        """Return the response the application answers the request with."""
        from werkzeug.wrappers import Response as WerkzeugResponse

        body = self.rendered_content
        response = WerkzeugResponse(
            body,
            status=self.status_code,
            headers=dict(self.headers),
        )

        if empty_body:
            response.set_data(b'')
        return response

    def has_header(self, header):
        return header in self.headers

    def set_header(self, header, value):
        self.headers[header] = value

    def del_header(self, header):
        self.headers.pop(header, None)
