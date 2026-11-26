"""The stored schema is the one an existing database was created with.

This replaces the pending migrations check of the Django binding: the schema is
built from the SQLAlchemy metadata, so what has to be guarded is that the
mapping keeps the table and column shape the data was written with.
"""

from sqlalchemy import inspect

from social_flask.db import Base
from social_flask.models import (
    Association,
    Code,
    Nonce,
    Partial,
    User,
    UserSocialAuth,
)

EXPECTED_COLUMNS = {
    "social_auth_user": {
        "id": None,
        "username": 150,
        "email": 254,
        "password": 128,
        "is_active": None,
        "first_name": 150,
        "last_name": 150,
    },
    "social_auth_usersocialauth": {
        "id": None,
        "user_id": None,
        "provider": 32,
        "uid": 255,
        "extra_data": None,
        "created": None,
        "modified": None,
    },
    "social_auth_nonce": {
        "id": None,
        "server_url": 255,
        "timestamp": None,
        "salt": 65,
    },
    "social_auth_association": {
        "id": None,
        "server_url": 255,
        "handle": 255,
        "secret": 255,
        "issued": None,
        "lifetime": None,
        "assoc_type": 64,
    },
    "social_auth_code": {
        "id": None,
        "email": 254,
        "code": 32,
        "verified": None,
        "timestamp": None,
    },
    "social_auth_partial": {
        "id": None,
        "token": 32,
        "next_step": None,
        "backend": 32,
        "data": None,
        "timestamp": None,
    },
}

EXPECTED_UNIQUE = {
    "social_auth_user": [{"username"}],
    "social_auth_usersocialauth": [{"provider", "uid"}],
    "social_auth_nonce": [{"server_url", "timestamp", "salt"}],
    "social_auth_association": [{"server_url", "handle"}],
    "social_auth_code": [{"code", "email"}],
    "social_auth_partial": [],
}


class TestMapping:
    def test_single_metadata(self):
        models = [User, UserSocialAuth, Nonce, Association, Code, Partial]
        assert all(model.metadata is Base.metadata for model in models)
        assert set(Base.metadata.tables) == set(EXPECTED_COLUMNS)

    def test_columns(self):
        for name, columns in EXPECTED_COLUMNS.items():
            table = Base.metadata.tables[name]
            assert [column.name for column in table.columns] == list(columns)
            for column_name, length in columns.items():
                assert getattr(table.columns[column_name].type, "length", None) == length

    def test_unique_constraints(self):
        for name, expected in EXPECTED_UNIQUE.items():
            table = Base.metadata.tables[name]
            found = [
                {column.name for column in constraint.columns}
                for constraint in table.constraints
                if constraint.__class__.__name__ == "UniqueConstraint"
            ]
            assert found == expected

    def test_indexes(self):
        indexed = {
            name: {column.name for index in table.indexes for column in index.columns}
            for name, table in Base.metadata.tables.items()
        }
        assert indexed == {
            "social_auth_user": set(),
            "social_auth_usersocialauth": {"uid"},
            "social_auth_nonce": set(),
            "social_auth_association": set(),
            "social_auth_code": {"code", "timestamp"},
            "social_auth_partial": {"token", "timestamp"},
        }

    def test_user_foreign_key(self):
        foreign_key = next(iter(UserSocialAuth.__table__.columns["user_id"].foreign_keys))
        assert foreign_key.target_fullname == "social_auth_user.id"
        assert foreign_key.ondelete == "CASCADE"


class TestCreatedSchema:
    def test_created_tables_match_the_mapping(self, app, engine):  # noqa: ARG002
        inspector = inspect(engine)
        assert set(inspector.get_table_names()) == set(EXPECTED_COLUMNS)
        for name, columns in EXPECTED_COLUMNS.items():
            assert {column["name"] for column in inspector.get_columns(name)} == set(columns)
