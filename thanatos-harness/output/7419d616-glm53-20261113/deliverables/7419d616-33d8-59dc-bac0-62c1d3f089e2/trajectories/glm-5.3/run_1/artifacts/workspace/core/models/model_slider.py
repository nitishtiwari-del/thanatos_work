"""The slider model."""

from __future__ import annotations

from datetime import datetime
from typing import Optional

from sqlalchemy import Boolean, DateTime, ForeignKey, String, Text
from sqlalchemy.orm import Mapped, mapped_column, relationship

from app import settings
from core.models.base import Base, PrimaryKey, utcnow
from core.models.model_user import slugify


def slider_image_file_path(instance, filename: str) -> str:
    f_name, ext = filename.split('.')
    allowed_chars = \
        "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._"
    sanitized_filename = ''.join(c for c in f_name if c in allowed_chars)
    slug = slugify(sanitized_filename)
    file_path = f'{settings.IMAGE_ROOT}/{slug}.{ext}'
    return file_path


class Slider(Base):
    __tablename__ = 'core_slider'

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    title: Mapped[str] = mapped_column(String(255), unique=True)
    description: Mapped[Optional[str]] = mapped_column(Text, nullable=True)
    link: Mapped[Optional[str]] = mapped_column(String(255), nullable=True)
    image: Mapped[Optional[str]] = mapped_column(String(100), nullable=True)
    is_active: Mapped[bool] = mapped_column(Boolean, default=False)
    is_approval: Mapped[bool] = mapped_column(Boolean, default=False)
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    approval_user_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_user.id'), nullable=True
    )
    user_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_user.id'), nullable=True
    )

    user = relationship(
        'User', foreign_keys=[user_id], lazy='selectin'
    )
    approval_user = relationship(
        'User', foreign_keys=[approval_user_id], lazy='selectin'
    )

    @property
    def image_url(self):
        image_url = None
        if self.image:
            image_url = self.image.replace(settings.APLICATION_NAME, '')
        return image_url

    def __str__(self):
        return self.title
