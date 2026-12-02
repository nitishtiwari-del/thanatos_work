"""The Flask-HTTPAuth layer, re-created faithfully and offline.

Two guards stand in for the upstream basic_auth and token_auth. Their error
envelopes and their WWW-Authenticate challenge are the observable contract:
basic auth answers a missing/bad credential with 401 and the literal challenge
'Form'; token auth answers a missing/bad bearer token with 401 and NO challenge
header. Both carry the flat {code,message,description} envelope, never the
Starlette {"detail":"Not authenticated"} shape.
"""

UNAUTHORIZED = {
    "code": 401,
    "message": "Unauthorized",
    "description": (
        "The server could not verify that you are authorized to access the "
        "URL requested. You either supplied the wrong credentials (e.g. a bad "
        "password), or your browser doesn't understand how to supply the "
        "credentials required."
    ),
}


def basic_challenge():
    """basic_auth.error_handler: 401 with WWW-Authenticate 'Form'."""
    return 401, dict(UNAUTHORIZED), {"WWW-Authenticate": "Form"}


def token_challenge():
    """token_auth.error_handler: 401 with NO WWW-Authenticate header."""
    return 401, dict(UNAUTHORIZED), {}
