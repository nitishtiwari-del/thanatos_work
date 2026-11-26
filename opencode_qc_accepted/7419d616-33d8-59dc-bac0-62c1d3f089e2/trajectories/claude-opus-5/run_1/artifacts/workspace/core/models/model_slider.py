from datetime import datetime
from typing import Any

from sqlalchemy import Boolean, DateTime, ForeignKey, String, Text
from sqlalchemy.orm import Mapped, Session, mapped_column, relationship

from app import settings
from app.utils import now, slugify

from .base import BLANK, FK_TYPE, PK_TYPE, CoreModel
from .model_user import User


def slider_image_file_path(instance: Any, filename: str) -> str:
    f_name, ext = filename.split('.')
    allowed_chars = \
        "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._"
    sanitized_filename = ''.join(c for c in f_name if c in allowed_chars)
    slug = slugify(sanitized_filename)
    file_path = f'{settings.IMAGE_ROOT}/{slug}.{ext}'
    return file_path


class Slider(CoreModel):
    """A banner shown on the front page."""

    __tablename__ = 'core_slider'

    id: Mapped[int] = mapped_column(PK_TYPE, primary_key=True,
                                    autoincrement=True)
    created_at: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                                 default=now)
    updated_at: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                                 default=now)
    title: Mapped[str] = mapped_column(String(255), unique=True)
    description: Mapped[str | None] = mapped_column(Text, nullable=True,
                                                    info=BLANK)
    link: Mapped[str | None] = mapped_column(String(255), nullable=True,
                                             info=BLANK)
    image: Mapped[str | None] = mapped_column(
        String(100), nullable=True,
        info={**BLANK, 'image': True, 'upload_to': slider_image_file_path})
    is_active: Mapped[bool] = mapped_column(Boolean, default=False)
    is_approval: Mapped[bool] = mapped_column(Boolean, default=False)
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    approval_user_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), nullable=True, info=BLANK)
    user_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), nullable=True, info=BLANK)

    approval_user: Mapped[User | None] = relationship(
        User, foreign_keys=[approval_user_id])
    user: Mapped[User | None] = relationship(User, foreign_keys=[user_id])

    def save(self, session: Session) -> 'Slider':
        session.add(self)
        session.commit()
        return self

    @property
    def image_url(self) -> str | None:
        image_url = None
        if self.image:
            image_url = f'/{self.image}'.replace(settings.APLICATION_NAME, '')
        return image_url

    def __str__(self) -> str:
        return self.title
