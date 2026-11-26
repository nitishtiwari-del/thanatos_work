"""The column types the models are stored with.

Django stores a big auto number as ``integer`` on SQLite, since the database
of a test answers with its row id, and as ``bigint`` everywhere else.
"""
from sqlalchemy import BigInteger, Integer

#: A big auto number, an integer on the databases that key their rows with one.
BIGINT = BigInteger().with_variant(Integer, 'sqlite')
