"""FastAPI dependency-style auth guards, pinned to the Flask-HTTPAuth contract.

A naive FastAPI dependency raises HTTPException(401) rendered as
{"detail":"Not authenticated"} with WWW-Authenticate "Bearer". These guards
instead emit the flat {code,message,description} envelope the source does, the
"Form" challenge on basic auth, and NO challenge header on bearer auth.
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
    return 401, dict(UNAUTHORIZED), {"WWW-Authenticate": "Form"}


def token_challenge():
    return 401, dict(UNAUTHORIZED), {}
