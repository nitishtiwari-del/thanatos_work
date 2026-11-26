#!/usr/bin/env bash

# Leave with the first failing command, the way the tests of the site ran before.
set -e

# Run the tests from the root of the project, wherever the script is called from.
cd "${0%/*}/.."

echo "Running the unit tests and flake8 of the Flask application in Docker"
echo ".........................."
docker compose run -T --rm app sh -c "python -m pytest && flake8"
