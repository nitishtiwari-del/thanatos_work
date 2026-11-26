# Python Social Auth - Flask

Python Social Auth is an easy to setup social authentication/registration
mechanism with support for several frameworks and auth providers.

## Description

This is the [Flask](https://flask.palletsprojects.com/) component of the
[python-social-auth ecosystem](https://github.com/python-social-auth/social-core),
it implements the needed functionality to integrate
[social-auth-core](https://github.com/python-social-auth/social-core)
in a Flask based project: a SQLAlchemy storage layer, a strategy wrapping the
Flask request, session, settings and template machinery, and the request time
glue (login/complete/disconnect endpoints, exception translation, template
context and a data cleanup command).

This package is a port of the Django binding (`social-auth-app-django`) to
Flask 3 and SQLAlchemy 2. The stored tables and columns are unchanged, so an
existing database keeps fitting the ported models.

## Flask version

This project focuses on the currently supported Flask releases.

## Documentation

Project documentation is available at <https://python-social-auth.readthedocs.io/>.

## Setup

```shell
pip install social-auth-app-flask
```

The binding is wired into an application with a single call:

```python
from flask import Flask
from sqlalchemy import create_engine

from social_flask import init_app

app = Flask(__name__)
app.config["SECRET_KEY"] = "..."
app.config["AUTHENTICATION_BACKENDS"] = [
    "social_core.backends.google.GoogleOAuth2",
    "social_core.backends.facebook.FacebookOAuth2",
]
engine = create_engine("sqlite:///social.db")
init_app(app, engine)
```

`init_app` binds the shared SQLAlchemy session to the engine, creates the
missing tables, registers the authentication blueprint (mounted at
`/login/<backend>`, `/complete/<backend>`, `/disconnect/<backend>` and
`/disconnect/<backend>/<association_id>` under an optional URL prefix),
registers the exception handler, the template context processors and the
`flask clearsocial` cleanup command, and installs a default strategy for code
paths that instantiate a backend with no arguments.

## Scoped out from the Django binding

A few Django-only facilities have no analogue in the port and were left out
deliberately:

- The admin site registration: Flask has no admin framework.
- The migration graph: schema creation comes from the SQLAlchemy metadata
  (`Base.metadata.create_all`) instead of a shipped migrations package.
- The `process_exception` middleware object protocol: Flask has no
  middleware chain; the same behaviour lives in an error handler registered
  by `init_app`.
- The server-side session store: Flask stores the session in a signed
  cookie, so there is no session engine to create, restore or key-cycle.
  `FlaskStrategy` therefore inherits the platform's session handling and
  `get_session_id()` returns `None`.

## Contributing

Contributions are welcome!

See the [CONTRIBUTING.md](https://github.com/python-social-auth/.github/blob/main/CONTRIBUTING.md) document for details.

## Versioning

This project follows [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html).

## License

This project follows the BSD license. See the [LICENSE](LICENSE) for details.

## Donations

This project welcomes donations to make the development sustainable, you can fund Python Social Auth on following platforms:

- [GitHub Sponsors](https://github.com/sponsors/python-social-auth/)
- [Open Collective](https://opencollective.com/python-social-auth)
