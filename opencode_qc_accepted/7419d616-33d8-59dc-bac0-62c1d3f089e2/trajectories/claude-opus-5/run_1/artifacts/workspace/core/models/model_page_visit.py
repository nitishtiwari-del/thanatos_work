from datetime import datetime

from sqlalchemy import (DateTime, ForeignKey, Index, Integer, String, Text)
from sqlalchemy.orm import Mapped, Session, mapped_column, relationship

from app.utils import now

from .base import BLANK, NOT_EDITABLE, FK_TYPE, PK_TYPE, CoreModel
from .model_user import User


METHOD_CHOICES = [
    ('GET', 'GET'),
    ('POST', 'POST'),
    ('PUT', 'PUT'),
    ('DELETE', 'DELETE'),
    ('PATCH', 'PATCH'),
]

DEVICE_TYPE_CHOICES = [
    ('mobile', 'mobile'),
    ('tablet', 'tablet'),
    ('desktop', 'desktop'),
]


class PageVisit(CoreModel):
    """One request a visitor made to the site."""

    __tablename__ = 'core_pagevisit'

    id: Mapped[int] = mapped_column(PK_TYPE, primary_key=True,
                                    autoincrement=True)
    path: Mapped[str] = mapped_column(String(255))
    content_id: Mapped[int | None] = mapped_column(Integer, nullable=True,
                                                   info=BLANK)
    timestamp: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=now, info=NOT_EDITABLE)
    ip_address: Mapped[str | None] = mapped_column(String(39), nullable=True,
                                                   info=BLANK)
    user_agent: Mapped[str | None] = mapped_column(Text, nullable=True,
                                                   info=BLANK)
    referrer: Mapped[str | None] = mapped_column(String(500), nullable=True,
                                                 info=BLANK)
    method: Mapped[str] = mapped_column(String(10),
                                        info={'choices': METHOD_CHOICES})
    device_type: Mapped[str] = mapped_column(
        String(50), default='unknown', info={'choices': DEVICE_TYPE_CHOICES})
    language: Mapped[str | None] = mapped_column(
        String(10), nullable=True, default='en', info=BLANK)
    browser: Mapped[str | None] = mapped_column(String(50), nullable=True,
                                                info=BLANK)
    os: Mapped[str | None] = mapped_column(String(50), nullable=True,
                                           info=BLANK)
    device_brand: Mapped[str | None] = mapped_column(String(50),
                                                     nullable=True,
                                                     info=BLANK)
    device_model: Mapped[str | None] = mapped_column(String(50),
                                                     nullable=True,
                                                     info=BLANK)
    ga_client_id: Mapped[str | None] = mapped_column(String(100),
                                                     nullable=True,
                                                     info=BLANK)
    ga_session_id: Mapped[str | None] = mapped_column(String(100),
                                                      nullable=True,
                                                      info=BLANK)
    gads_id: Mapped[str | None] = mapped_column(String(100), nullable=True,
                                                info=BLANK)
    gpi_uid: Mapped[str | None] = mapped_column(String(100), nullable=True,
                                                info=BLANK)
    user_id: Mapped[int | None] = mapped_column(
        FK_TYPE, ForeignKey('core_user.id'), nullable=True, info=BLANK)

    user: Mapped[User | None] = relationship(User)

    __table_args__ = (
        Index('core_pagevi_timesta_df0357_idx', 'timestamp'),
        Index('core_pagevi_device__d70e25_idx', 'device_type'),
        Index('core_pagevi_ip_addr_037b80_idx', 'ip_address'),
    )

    ordering = ['-timestamp']

    def save(self, session: Session) -> 'PageVisit':
        session.add(self)
        session.commit()
        return self

    def __str__(self) -> str:
        return f'{self.user} visited {self.path} at {self.timestamp}'
