from datetime import datetime

from sqlalchemy import DateTime, ForeignKey, String, select
from sqlalchemy.orm import Mapped, Session, mapped_column, relationship

from app.db import Base
from app.security import generate_token_key
from app.utils import now

from .base import FK_TYPE
from .model_user import User


class Token(Base):
    """The auth token of an account, one per account."""

    __tablename__ = 'authtoken_token'
    __app_label__ = 'authtoken'

    key: Mapped[str] = mapped_column(String(40), primary_key=True)
    created: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                              default=now)
    user_id: Mapped[int] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), unique=True)

    user: Mapped[User] = relationship(User)

    @classmethod
    def get_or_create(cls, session: Session,
                      user: User) -> tuple['Token', bool]:
        """Return the token of an account, minting one the first time."""
        token = session.scalars(
            select(cls).where(cls.user_id == user.id)).first()
        if token is not None:
            return token, False
        token = cls(key=generate_token_key(), user_id=user.id)
        session.add(token)
        session.commit()
        return token, True

    def __str__(self) -> str:
        return self.key
