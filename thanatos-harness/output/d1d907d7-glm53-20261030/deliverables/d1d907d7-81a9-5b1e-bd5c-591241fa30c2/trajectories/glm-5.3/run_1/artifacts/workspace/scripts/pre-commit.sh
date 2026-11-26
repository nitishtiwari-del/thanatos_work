#!/usr/bin/env bash

echo "Running pre-commit hook"
./scripts/run-flask-tests.sh

# $? holds the exit status of the last command.
if [ $? -ne 0 ]; then
    echo "Unit tests or flake8 must pass before commit!"
    exit 1
fi
