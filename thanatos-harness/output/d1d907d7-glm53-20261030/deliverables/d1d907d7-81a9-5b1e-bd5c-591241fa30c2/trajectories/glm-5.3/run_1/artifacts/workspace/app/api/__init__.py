"""The layer the API of the site is built on.

It holds the request and response objects, the negotiation between them, the
permissions and the authentication of a request, the pagination of a collection
and the serializers the views render their answers with.
"""
from app.api import status  # noqa: E402,F401
