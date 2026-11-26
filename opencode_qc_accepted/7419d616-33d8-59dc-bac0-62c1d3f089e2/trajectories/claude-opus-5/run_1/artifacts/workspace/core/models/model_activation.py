import uuid
from datetime import datetime, timedelta

from sqlalchemy import Boolean, DateTime, ForeignKey, Uuid, update
from sqlalchemy.orm import Mapped, Session, mapped_column, relationship

from app.utils import make_aware, now

from .base import NOT_EDITABLE, FK_TYPE, PK_TYPE, CoreModel
from .model_user import User


class ActivationCode(CoreModel):
    """The code a new account is activated with."""

    __tablename__ = 'core_activationcode'

    id: Mapped[int] = mapped_column(PK_TYPE, primary_key=True,
                                    autoincrement=True)
    code: Mapped[uuid.UUID] = mapped_column(
        Uuid(as_uuid=True), default=uuid.uuid4, info=NOT_EDITABLE)
    created_at: Mapped[datetime] = mapped_column(DateTime(timezone=True),
                                                 default=now)
    expires_at: Mapped[datetime] = mapped_column(DateTime(timezone=True))
    is_used: Mapped[bool] = mapped_column(Boolean, default=False)
    user_id: Mapped[int] = mapped_column(FK_TYPE, ForeignKey('core_user.id'))

    user: Mapped[User] = relationship(User)

    def save(self, session: Session) -> 'ActivationCode':
        if not self.expires_at:
            self.expires_at = now() + timedelta(hours=24)
        session.add(self)
        session.commit()
        return self

    @property
    def is_expired(self) -> bool:
        return now() > make_aware(self.expires_at)

    @classmethod
    def create_activation_code(cls, session: Session,
                               user: User) -> 'ActivationCode':
        """Retire the codes of an account and record a fresh one."""
        session.execute(
            update(cls)
            .where(cls.user_id == user.id, cls.is_used.is_(False))
            .values(is_used=True)
        )
        session.commit()
        return cls(user_id=user.id).save(session)

    def __str__(self) -> str:
        return str(self.code)
