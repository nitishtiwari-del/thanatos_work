"""The article model."""

from __future__ import annotations

from datetime import datetime
from typing import Optional

from sqlalchemy import (
    Boolean, DateTime, ForeignKey, Integer, String, Text, select,
)
from sqlalchemy.orm import Mapped, mapped_column, relationship

from app import settings
from core.models.base import Base, PrimaryKey, utcnow
from core.models.model_user import slugify


def article_image_file_path(instance, filename: str) -> str:
    f_name, ext = filename.split('.')
    allowed_chars = \
        "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._"
    sanitized_filename = ''.join(
        c for c in f_name if c in allowed_chars).strip()
    slug = slugify(sanitized_filename)
    folder = instance.pk if instance.pk else 'temp'
    file_path = f'{settings.ARTICLE_ROOT}{folder}/{slug}.{ext}'
    return file_path


class Article(Base):
    __tablename__ = 'core_article'

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    title: Mapped[str] = mapped_column(String(255), unique=True)
    title_h1: Mapped[str] = mapped_column(String(255))
    description: Mapped[str] = mapped_column(Text, default='')
    content: Mapped[str] = mapped_column(Text, default='')
    image: Mapped[Optional[str]] = mapped_column(String(100), nullable=True)
    read_count: Mapped[int] = mapped_column(Integer, default=0)
    slug: Mapped[str] = mapped_column(String(150), unique=True)
    user_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_user.id'), nullable=True
    )
    is_active: Mapped[bool] = mapped_column(Boolean, default=False)
    is_approval: Mapped[bool] = mapped_column(Boolean, default=False)
    approval_user_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_user.id'), nullable=True
    )
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)

    user = relationship(
        'User', foreign_keys=[user_id], lazy='selectin'
    )
    approval_user = relationship(
        'User', foreign_keys=[approval_user_id], lazy='selectin'
    )
    categories = relationship(
        'Category', secondary='core_article_categories',
        back_populates='articles', lazy='selectin',
    )

    @property
    def comments(self):
        """The article comments the content type records."""
        from sqlalchemy.orm import object_session

        from app import query
        from core.models import Comment, ContentType

        session = object_session(self)
        article_type = ContentType.get_for_model(session, Article)
        return query.filter(
            session, Comment,
            Comment.content_type_id == article_type.pk,
            Comment.object_id == self.pk,
        ).order_by(Comment.id)

    def get_slug(self, session) -> str:
        """A slug unique in the table, the row itself included in the
        search."""
        slug = slugify(self.title_h1.replace('ı', 'i'))
        unique = slug
        number = 1

        while session.scalar(select(Article.id).where(Article.slug == unique)):
            unique = '{}-{}'.format(slug, number)
            number += 1

        return unique

    def save(self, session) -> 'Article':
        """Persist the row, defaulting ``title_h1`` to ``title``."""
        if not self.title_h1:
            self.title_h1 = self.title
        self.updated_at = utcnow()
        self.slug = self.get_slug(session)
        return super().save(session)

    @property
    def image_url(self):
        image_url = None
        if self.image:
            image_url = self.image.replace(settings.APLICATION_NAME, '')
        return image_url

    def __str__(self):
        return self.title
