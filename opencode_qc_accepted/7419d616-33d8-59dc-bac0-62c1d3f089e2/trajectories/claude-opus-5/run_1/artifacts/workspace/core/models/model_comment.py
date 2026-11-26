from datetime import datetime

from sqlalchemy import (Boolean, DateTime, ForeignKey, Integer, String, Text,
                        select)
from sqlalchemy.orm import Mapped, mapped_column, object_session, relationship

from app.utils import now

from .base import BLANK, FK_TYPE, PK_TYPE, CoreModel
from .model_content_type import ContentType
from .model_user import User


class Comment(CoreModel):
    """What a reader wrote under an article or under another comment."""

    __tablename__ = 'core_comment'

    id: Mapped[int] = mapped_column(PK_TYPE, primary_key=True,
                                    autoincrement=True)
    object_id: Mapped[int] = mapped_column(Integer)
    created_at: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                                 default=now)
    content: Mapped[str] = mapped_column(Text, default='', info=BLANK)
    email: Mapped[str] = mapped_column(String(100))
    name: Mapped[str] = mapped_column(String(50))
    ip: Mapped[str] = mapped_column(String(100))
    is_active: Mapped[bool] = mapped_column(Boolean, default=False)
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    content_type_id: Mapped[int] = mapped_column(
        FK_TYPE, ForeignKey('django_content_type.id'))
    user_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), nullable=True, info=BLANK)

    content_type: Mapped[ContentType] = relationship(ContentType)
    user: Mapped[User | None] = relationship(User)

    @property
    def comments(self) -> list['Comment']:
        """The replies written under this comment."""
        session = object_session(self)
        content_type = ContentType.get_for_model(session, Comment)
        return list(session.scalars(
            select(Comment)
            .where(Comment.content_type_id == content_type.id,
                   Comment.object_id == self.id)
            .order_by(Comment.id)
        ))

    def __str__(self) -> str:
        return self.content
