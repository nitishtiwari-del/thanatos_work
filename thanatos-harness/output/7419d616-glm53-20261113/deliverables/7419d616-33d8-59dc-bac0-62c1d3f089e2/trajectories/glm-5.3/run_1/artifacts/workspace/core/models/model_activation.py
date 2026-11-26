"""The activation code model."""

from __future__ import annotations

import uuid
from datetime import datetime, timedelta, timezone
from uuid import UUID

from sqlalchemy import (
    Boolean, DateTime, ForeignKey, Uuid, update,
)
from sqlalchemy.orm import Mapped, mapped_column, relationship

from core.models.base import Base, PrimaryKey, utcnow


class ActivationCode(Base):
    __tablename__ = 'core_activationcode'

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    code: Mapped[UUID] = mapped_column(Uuid(as_uuid=True), default=uuid.uuid4)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    expires_at: Mapped[datetime] = mapped_column(DateTime(timezone=True))
    is_used: Mapped[bool] = mapped_column(Boolean, default=False)
    user_id: Mapped[int] = mapped_column(ForeignKey('core_user.id'))

    user = relationship('User', lazy='selectin')

    @property
    def is_expired(self) -> bool:
        now = utcnow()
        expires_at = self.expires_at
        if expires_at.tzinfo is None:
            expires_at = expires_at.replace(tzinfo=timezone.utc)
        return now > expires_at

    def save(self, session) -> 'ActivationCode':
        """Persist the row, defaulting the expiry to a day from now."""
        if not self.expires_at:
            self.expires_at = utcnow() + timedelta(hours=24)
        return super().save(session)

    @classmethod
    def create_activation_code(cls, session, user) -> 'ActivationCode':
        """Retire the previous codes and mint a fresh one for the account."""
        session.execute(
            update(cls)
            .where(cls.user_id == user.pk, cls.is_used.is_(False))
            .values(is_used=True)
        )
        activation = cls(user=user)
        activation.save(session)
        return activation
