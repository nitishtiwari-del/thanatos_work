from typing import Any

from sqlalchemy import String, select
from sqlalchemy.orm import Mapped, Session, mapped_column

from app.db import Base

from .base import PK_TYPE


class ContentType(Base):
    """The frozen numbering a generic relation points at."""

    __tablename__ = 'django_content_type'
    __app_label__ = 'contenttypes'

    id: Mapped[int] = mapped_column(PK_TYPE, primary_key=True,
                                    autoincrement=True)
    app_label: Mapped[str] = mapped_column(String(100))
    model: Mapped[str] = mapped_column(String(100))

    @classmethod
    def get_for_model(cls, session: Session, model: Any) -> 'ContentType':
        """Return the content type of a model class."""
        return session.scalars(
            select(cls).where(
                cls.app_label == model.__app_label__,
                cls.model == model.__name__.lower(),
            )
        ).one()

    def __str__(self) -> str:
        return f'{self.app_label} | {self.model}'
