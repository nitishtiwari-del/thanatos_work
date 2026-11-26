from datetime import datetime

from sqlalchemy import Boolean, DateTime, ForeignKey, String, Text
from sqlalchemy.orm import Mapped, Session, mapped_column, relationship

from app.utils import now

from .base import BLANK, FK_TYPE, PK_TYPE, CoreModel
from .model_user import User


class Message(CoreModel):
    """A message one account sent another."""

    __tablename__ = 'core_message'

    id: Mapped[int] = mapped_column(PK_TYPE, primary_key=True,
                                    autoincrement=True)
    created_at: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                                 default=now)
    subject: Mapped[str] = mapped_column(String(255))
    content: Mapped[str] = mapped_column(Text)
    ip: Mapped[str] = mapped_column(String(100))
    is_read: Mapped[bool] = mapped_column(Boolean, default=False)
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    is_sender_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    sender_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), nullable=True, info=BLANK)
    user_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), nullable=True, info=BLANK)

    sender: Mapped[User | None] = relationship(User, foreign_keys=[sender_id])
    user: Mapped[User | None] = relationship(User, foreign_keys=[user_id])

    def save(self, session: Session) -> 'Message':
        session.add(self)
        session.commit()
        return self

    def __str__(self) -> str:
        return self.subject
