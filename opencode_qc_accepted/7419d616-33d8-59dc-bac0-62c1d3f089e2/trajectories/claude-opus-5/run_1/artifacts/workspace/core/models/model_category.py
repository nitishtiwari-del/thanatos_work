from datetime import datetime

from sqlalchemy import (DateTime, ForeignKey, SmallInteger, String, Text,
                        select)
from sqlalchemy.orm import Mapped, Session, mapped_column, object_session, \
    relationship

from app.utils import now, slugify

from .base import BLANK, NOT_EDITABLE, FK_TYPE, PK_TYPE, CoreModel
from .model_user import User


class Category(CoreModel):
    """A subject articles are filed under."""

    __tablename__ = 'core_category'

    id: Mapped[int] = mapped_column(PK_TYPE, primary_key=True,
                                    autoincrement=True)
    created_at: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                                 default=now)
    updated_at: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                                 default=now)
    name: Mapped[str] = mapped_column(String(255), unique=True)
    title: Mapped[str] = mapped_column(String(255), unique=True)
    title_h1: Mapped[str] = mapped_column(String(255))
    description: Mapped[str | None] = mapped_column(Text, nullable=True,
                                                    info=BLANK)
    content: Mapped[str | None] = mapped_column(Text, nullable=True,
                                                info=BLANK)
    short_name: Mapped[str] = mapped_column(String(100), unique=True)
    slug: Mapped[str] = mapped_column(String(150), unique=True,
                                      info=NOT_EDITABLE)
    sort: Mapped[int | None] = mapped_column(SmallInteger, nullable=True,
                                             default=0)
    user_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), nullable=True, info=BLANK)
    parent_category_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_category.id'), nullable=True, info=BLANK)

    user: Mapped[User | None] = relationship(User)
    parent_category: Mapped['Category | None'] = relationship(
        'Category', remote_side=[id])

    def get_slug(self, session: Session) -> str:
        slug = slugify(self.name.replace('ı', 'i'))
        unique = slug
        number = 1

        while session.scalars(
                select(Category.id).where(Category.slug == unique)).first():
            unique = '{}-{}'.format(slug, number)
            number += 1

        return unique

    def save(self, session: Session) -> 'Category':
        if not self.title_h1:
            self.title_h1 = self.title

        self.updated_at = now()
        self.slug = self.get_slug(session)

        session.add(self)
        session.commit()

        return self

    @property
    def category_set(self) -> list['Category']:
        """The categories filed directly under this one."""
        session = object_session(self)
        return list(session.scalars(
            select(Category)
            .where(Category.parent_category_id == self.id)
            .order_by(Category.id)
        ))

    @property
    def full_category_name(self) -> str:
        return self.__str__()

    def __str__(self) -> str:
        full_path = [self.name]
        k = self.parent_category
        while k is not None:
            full_path.append(k.name)
            k = k.parent_category

        full_path = ' / '.join(full_path[::-1])

        return full_path
