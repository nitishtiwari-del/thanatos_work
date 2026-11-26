"""What the models of the core app share.

A column's ``info`` carries what the serializers need to know about it beyond
its type: whether it may be sent blank, whether it may be written at all and
which values it accepts.
"""

from sqlalchemy import BigInteger, Integer

from app.db import Base


#: A primary key that counts up on every backend the project is run on.
PK_TYPE = BigInteger().with_variant(Integer, 'sqlite')

#: The type of a column pointing at a primary key.
FK_TYPE = PK_TYPE

BLANK = {'blank': True}
NOT_EDITABLE = {'editable': False}


class CoreModel(Base):
    """A model of the core app."""

    __abstract__ = True
    __app_label__ = 'core'
