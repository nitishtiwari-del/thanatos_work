# The Api of Pythontr.com

## We develop pythontr_api for pythontr.com

Pythontr Api is a Starlette project: the routes are plain ASGI views, the
rows are SQLAlchemy models and the schema is built by Alembic.

- `app` — the settings, the HTTP layer (`wire`, `middleware`, `routing`,
  `views`, `serializers`), the database, mail and security
- `core` — the models, the page envelope, the model registry and the
  commands
- `recipe` — the categories, articles, sliders, comments and messages
- `user` — the accounts, their tokens and the staff API under
  `/api/user/admin`

The ASGI application is `app.main:app`.

## Development Notes

Start project on docker compose

Tips:

- docker compose run app sh -c "python -m core.management.commands.wait_for_db" # Wait for the database
- docker compose run app sh -c "alembic upgrade head" # Build the schema
- docker compose run app sh -c "alembic revision -m 'what changed'" # Write a revision
- docker compose run app sh -c "pytest && flake8" # Test
- docker compose run app sh -c "gunicorn --worker-class uvicorn.workers.UvicornWorker --bind 0.0.0.0:8000 app.main:app" # Serve

Single Test:

- docker compose run app sh -c "pytest user/admin/tests/test_user_admin_api.py::test_the_directory_lists_newest_first"

## Git Hooks Install for quality check on codes

- chmod u+x scripts/install-hooks.sh
- sh scripts/install-hooks.sh

# exec: "docker-credential-desktop.exe": executable file not found in $PATH

- vim ~/.docker/config.json
- rename credsStore to credStore
