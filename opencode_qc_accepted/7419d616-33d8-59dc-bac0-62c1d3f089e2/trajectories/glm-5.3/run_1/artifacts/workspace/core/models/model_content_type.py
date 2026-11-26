"""The content type and the auth token, the two framework tables that stay."""

from __future__ import annotations

import secrets
from datetime import datetime

from sqlalchemy import ForeignKey, String, select
from sqlalchemy.orm import Mapped, mapped_column, relationship

from core.models.base import Base, PrimaryKey, utcnow


class ContentType(Base):
    """The frozen registry of the models the comment content types point at."""

    __tablename__ = 'django_content_type'

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    app_label: Mapped[str] = mapped_column(String(100))
    model: Mapped[str] = mapped_column(String(100))

    @classmethod
    def get_for_model(cls, session, model) -> 'ContentType':
        """Resolve the registry row of a model class or instance."""
        if isinstance(model, type):
            name = model.__name__
        else:
            name = type(model).__name__
        row = session.scalar(
            select(ContentType).where(
                ContentType.app_label == 'core',
                ContentType.model == name.lower(),
            )
        )
        if row is None:
            raise ValueError(
                'ContentType entry for core.%s is missing.' % name.lower()
            )
        return row


class Token(Base):
    """The auth token, 40 lower case hexadecimal characters per account."""

    __tablename__ = 'authtoken_token'

    key: Mapped[str] = mapped_column(String(40), primary_key=True)
    created: Mapped[datetime] = mapped_column(default=utcnow)
    user_id: Mapped[int] = mapped_column(
        ForeignKey('core_user.id'), unique=True
    )

    user = relationship('User', lazy='selectin')

    @property
    def pk(self) -> str:
        """The primary key, beside ``id`` as the retired stack spelled it."""
        return self.key

    @classmethod
    def get_or_create(cls, session, user) -> 'Token':
        """Return the account's token, minting it on first use."""
        token = session.scalar(select(Token).where(Token.user_id == user.pk))
        if token is None:
            token = cls(key=secrets.token_hex(20), user=user)
            session.add(token)
            session.flush()
        return token
