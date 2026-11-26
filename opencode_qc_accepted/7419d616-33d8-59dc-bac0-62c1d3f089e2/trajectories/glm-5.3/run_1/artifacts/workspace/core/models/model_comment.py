"""The comment model, attached to articles and to other comments."""

from __future__ import annotations

from datetime import datetime
from typing import Optional

from sqlalchemy import BigInteger, Boolean, DateTime, ForeignKey, String, Text
from sqlalchemy.orm import Mapped, mapped_column, relationship

from core.models.base import Base, PrimaryKey, utcnow


class Comment(Base):
    __tablename__ = 'core_comment'

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    object_id: Mapped[int] = mapped_column(BigInteger)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    content: Mapped[str] = mapped_column(Text, default='')
    email: Mapped[str] = mapped_column(String(100))
    name: Mapped[str] = mapped_column(String(50))
    ip: Mapped[str] = mapped_column(String(100))
    is_active: Mapped[bool] = mapped_column(Boolean, default=False)
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    content_type_id: Mapped[int] = mapped_column(
        ForeignKey('django_content_type.id')
    )
    user_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_user.id'), nullable=True
    )

    user = relationship('User', lazy='selectin')
    content_type = relationship('ContentType', lazy='selectin')

    def __str__(self):
        return self.content
