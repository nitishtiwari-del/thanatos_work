# Pythontr API

The backend of [pythontr.com](https://www.pythontr.com), a Flask 3.0 API on
Flask-SQLAlchemy and Alembic, marshmallow validating its requests.

## Running the site

```sh
docker compose -f docker-compose.yml.example up
```

The application waits for its database, migrates it and then serves the API on
port 8000.

## Running the commands of the site

```sh
python manage.py --help        # the commands of Flask
python manage.py wait_for_db   # wait until the database answers
python manage.py db upgrade    # migrate the database
python manage.py run           # serve the site
```

## Running the tests of the site

```sh
pip install -r requirements.txt -r requirements.dev.txt
python -m pytest
flake8
```
