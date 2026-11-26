"""The message model."""

from __future__ import annotations

from datetime import datetime
from typing import Optional

from sqlalchemy import Boolean, DateTime, ForeignKey, String, Text
from sqlalchemy.orm import Mapped, mapped_column, relationship

from core.models.base import Base, PrimaryKey, utcnow


class Message(Base):
    __tablename__ = 'core_message'

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    subject: Mapped[str] = mapped_column(String(255))
    content: Mapped[str] = mapped_column(Text)
    ip: Mapped[str] = mapped_column(String(100))
    is_read: Mapped[bool] = mapped_column(Boolean, default=False)
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    is_sender_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    sender_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_user.id'), nullable=True
    )
    user_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_user.id'), nullable=True
    )

    sender = relationship(
        'User', foreign_keys=[sender_id], lazy='selectin'
    )
    user = relationship('User', foreign_keys=[user_id], lazy='selectin')

    def __str__(self):
        return self.subject
