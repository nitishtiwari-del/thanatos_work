import os
import shutil
from datetime import datetime
from typing import Any

from sqlalchemy import (Boolean, Column, DateTime, ForeignKey, Integer, Table,
                        String, Text, UniqueConstraint, select)
from sqlalchemy.orm import Mapped, Session, mapped_column, object_session, \
    relationship

from app import settings
from app.utils import now, slugify

from .base import BLANK, NOT_EDITABLE, FK_TYPE, PK_TYPE, CoreModel
from .model_category import Category
from .model_comment import Comment
from .model_content_type import ContentType
from .model_user import User


def article_image_file_path(instance: Any, filename: str) -> str:
    f_name, ext = filename.split('.')
    allowed_chars = \
        "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._"
    sanitized_filename = ''.join(
        c for c in f_name if c in allowed_chars).strip()
    slug = slugify(sanitized_filename)
    folder = instance.pk if instance.pk else 'temp'
    file_path = f'{settings.ARTICLE_ROOT}{folder}/{slug}.{ext}'
    return file_path


article_categories = Table(
    'core_article_categories',
    CoreModel.metadata,
    Column('id', PK_TYPE, primary_key=True, autoincrement=True),
    Column('article_id', FK_TYPE, ForeignKey('core_article.id'),
           nullable=False),
    Column('category_id', FK_TYPE, ForeignKey('core_category.id'),
           nullable=False),
    UniqueConstraint('article_id', 'category_id'),
)


class Article(CoreModel):
    """A published text."""

    __tablename__ = 'core_article'

    id: Mapped[int] = mapped_column(PK_TYPE, primary_key=True,
                                    autoincrement=True)
    created_at: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                                 default=now)
    updated_at: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                                 default=now)
    title: Mapped[str] = mapped_column(String(255), unique=True)
    title_h1: Mapped[str] = mapped_column(String(255))
    description: Mapped[str] = mapped_column(Text, default='', info=BLANK)
    content: Mapped[str] = mapped_column(Text, default='', info=BLANK)
    image: Mapped[str | None] = mapped_column(
        String(100), nullable=True,
        info={**BLANK, 'image': True, 'upload_to': article_image_file_path})
    read_count: Mapped[int] = mapped_column(Integer, default=0)
    slug: Mapped[str] = mapped_column(String(150), unique=True,
                                      info=NOT_EDITABLE)
    user_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), nullable=True, info=BLANK)
    is_active: Mapped[bool] = mapped_column(Boolean, default=False)
    is_approval: Mapped[bool] = mapped_column(Boolean, default=False)
    approval_user_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), nullable=True, info=BLANK)
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)

    user: Mapped[User | None] = relationship(
        User, foreign_keys=[user_id])
    approval_user: Mapped[User | None] = relationship(
        User, foreign_keys=[approval_user_id])
    categories: Mapped[list[Category]] = relationship(
        Category, secondary=article_categories,
        order_by=article_categories.c.id)

    def get_slug(self, session: Session) -> str:
        slug = slugify(self.title_h1.replace('ı', 'i'))
        unique = slug
        number = 1

        while session.scalars(
                select(Article.id).where(Article.slug == unique)).first():
            unique = '{}-{}'.format(slug, number)
            number += 1

        return unique

    def save(self, session: Session) -> 'Article':
        if not self.title_h1:
            self.title_h1 = self.title

        self.updated_at = now()
        self.slug = self.get_slug(session)

        session.add(self)
        session.commit()

        if self.image and 'temp' in self.image:
            filename = os.path.basename(self.image).strip()
            new_path = f'{settings.ARTICLE_ROOT}{self.pk}/{filename}'
            stored = os.path.join(settings.BASE_DIR, new_path)
            os.makedirs(os.path.dirname(stored), exist_ok=True)

            old_path = os.path.join(settings.BASE_DIR, self.image)
            self.image = new_path
            session.commit()

            if os.path.exists(old_path):
                shutil.move(old_path, stored)

        return self

    @property
    def comments(self) -> list[Comment]:
        """The comments written under this article."""
        session = object_session(self)
        content_type = ContentType.get_for_model(session, Article)
        return list(session.scalars(
            select(Comment)
            .where(Comment.content_type_id == content_type.id,
                   Comment.object_id == self.id)
            .order_by(Comment.id)
        ))

    @property
    def image_url(self) -> str | None:
        image_url = None
        if self.image:
            image_url = f'/{self.image}'.replace(settings.APLICATION_NAME, '')
        return image_url

    def __str__(self) -> str:
        return self.title
