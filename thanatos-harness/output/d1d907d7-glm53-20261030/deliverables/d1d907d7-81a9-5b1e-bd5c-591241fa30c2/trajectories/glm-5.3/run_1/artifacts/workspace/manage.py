#!/usr/bin/env python
"""The command line of the site, a group of the commands of Flask."""
import os


def main():
    """Run the command line of the site."""
    os.environ.setdefault('FLASK_APP', 'app')

    from flask.cli import FlaskGroup

    from app import create_app
    from core.cli import register_commands

    application = create_app()
    register_commands(application)

    FlaskGroup(create_app=lambda: application)()


if __name__ == '__main__':
    main()
