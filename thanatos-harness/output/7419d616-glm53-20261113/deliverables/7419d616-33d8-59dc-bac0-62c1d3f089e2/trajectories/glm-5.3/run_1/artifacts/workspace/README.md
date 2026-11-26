# The Api of Pythontr.com

## We develop pythontr_api for pythontr.com

Pythontr Api is a Starlette api project

## Development Notes

Start project on docker compose

Tips:

- docker compose run app sh -c "alembic upgrade head" # Build the schema
- docker compose run app sh -c "alembic revision --autogenerate" # Make migrations
- docker compose run app sh -c "pytest && flake8" # Test
- docker compose run app sh -c "python -m core.management.commands.wait_for_db" # Wait for the database

Single Test:

- docker compose run app sh -c "pytest user.admin.tests.test_user_admin_api"

## Git Hooks Install for quality check on codes

- chmod u+x scripts/install-hooks.sh
- sh scripts/install-hooks.sh

# exec: "docker-credential-desktop.exe": executable file not found in $PATH

- vim ~/.docker/config.json
- rename credsStore to credStore
