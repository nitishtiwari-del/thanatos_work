"""The category model."""

from __future__ import annotations

from datetime import datetime
from typing import Optional

from sqlalchemy import (
    DateTime, ForeignKey, SmallInteger, String, Text, select,
)
from sqlalchemy.orm import Mapped, mapped_column, relationship

from core.models.base import Base, PrimaryKey, utcnow
from core.models.model_user import slugify


class Category(Base):
    __tablename__ = 'core_category'

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    name: Mapped[str] = mapped_column(String(255), unique=True)
    title: Mapped[str] = mapped_column(String(255), unique=True)
    title_h1: Mapped[str] = mapped_column(String(255))
    description: Mapped[Optional[str]] = mapped_column(Text, nullable=True)
    content: Mapped[Optional[str]] = mapped_column(Text, nullable=True)
    short_name: Mapped[str] = mapped_column(String(100), unique=True)
    slug: Mapped[str] = mapped_column(String(150), unique=True)
    sort: Mapped[Optional[int]] = mapped_column(SmallInteger, nullable=True)
    user_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_user.id'), nullable=True
    )
    parent_category_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_category.id'), nullable=True
    )

    parent_category = relationship(
        'Category', remote_side='Category.id', lazy='selectin'
    )
    user = relationship('User', lazy='selectin')
    category_set = relationship(
        'Category', back_populates='parent_category', lazy='selectin',
    )
    articles = relationship(
        'Article', secondary='core_article_categories',
        back_populates='categories', lazy='selectin',
    )

    def get_slug(self, session) -> str:
        """A slug unique in the table, the row itself included in the
        search."""
        slug = slugify(self.name.replace('ı', 'i'))
        unique = slug
        number = 1

        while session.scalar(
                select(Category.id).where(Category.slug == unique)):
            unique = '{}-{}'.format(slug, number)
            number += 1

        return unique

    def save(self, session) -> 'Category':
        """Persist the row, defaulting ``title_h1`` to ``title``."""
        if not self.title_h1:
            self.title_h1 = self.title
        self.updated_at = utcnow()
        self.slug = self.get_slug(session)
        return super().save(session)

    @property
    def full_category_name(self) -> str:
        """The parent chain joined with ``" / "``, parent first."""
        full_path = [self.name]
        category = self.parent_category
        while category is not None:
            full_path.append(category.name)
            category = category.parent_category

        return ' / '.join(full_path[::-1])

    def __str__(self):
        return self.full_category_name


class ArticleCategory(Base):
    """The join table between articles and categories."""

    __tablename__ = 'core_article_categories'

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    article_id: Mapped[int] = mapped_column(ForeignKey('core_article.id'))
    category_id: Mapped[int] = mapped_column(ForeignKey('core_category.id'))
