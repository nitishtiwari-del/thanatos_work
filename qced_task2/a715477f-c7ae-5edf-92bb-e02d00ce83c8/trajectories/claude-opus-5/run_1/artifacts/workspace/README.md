# Python Social Auth - Flask

Python Social Auth is an easy to setup social authentication/registration
mechanism with support for several frameworks and auth providers.

## Description

This is the [Flask](https://flask.palletsprojects.com/) component of the
[python-social-auth ecosystem](https://github.com/python-social-auth/social-core),
it implements the needed functionality to integrate
[social-auth-core](https://github.com/python-social-auth/social-core)
in a Flask based project. The storage layer is built on
[SQLAlchemy](https://www.sqlalchemy.org/).

## Flask version

This project will focus on the currently supported Flask releases, starting
with Flask 3.0 and SQLAlchemy 2.0.

Backward compatibility with unsupported versions won't be enforced.

## Documentation

Project documentation is available at <https://python-social-auth.readthedocs.io/>.

## Setup

```shell
pip install social-auth-app-flask
```

Wire the authentication endpoints, the storage and the data cleanup command
into your application:

```python
from flask import Flask
from sqlalchemy import create_engine

import social_flask

app = Flask(__name__)
app.config["SECRET_KEY"] = ...
app.config["AUTHENTICATION_BACKENDS"] = [
    "social_core.backends.github.GithubOAuth2",
]

engine = create_engine("sqlite:///social.db")
social_flask.init_app(app, engine)
```

The blueprint exposes `social.begin`, `social.complete`, `social.disconnect`
and `social.disconnect_individual`, and `flask clearsocial` removes expired
verification codes and partial pipeline data.

## Contributing

Contributions are welcome!

Only the core and framework modules are currently in development. All others are in maintenance only mode, and maintainers are especially welcome there.

See the [CONTRIBUTING.md](https://github.com/python-social-auth/.github/blob/main/CONTRIBUTING.md) document for details.

## Versioning

This project follows [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html).

## License

This project follows the BSD license. See the [LICENSE](LICENSE) for details.

## Donations

This project welcomes donations to make the development sustainable, you can fund Python Social Auth on following platforms:

- [GitHub Sponsors](https://github.com/sponsors/python-social-auth/)
- [Open Collective](https://opencollective.com/python-social-auth)
