"""The page visit model."""

from __future__ import annotations

from datetime import datetime
from typing import Optional

from sqlalchemy import (
    DateTime, ForeignKey, Index, Integer, String, Text,
)
from sqlalchemy.orm import Mapped, mapped_column, relationship

from core.models.base import Base, PrimaryKey, utcnow

METHOD_CHOICES = [
    ('GET', 'GET'), ('POST', 'POST'), ('PUT', 'PUT'),
    ('DELETE', 'DELETE'), ('PATCH', 'PATCH'),
]
DEVICE_TYPE_CHOICES = [
    ('mobile', 'mobile'), ('tablet', 'tablet'), ('desktop', 'desktop'),
]


class PageVisit(Base):
    __tablename__ = 'core_pagevisit'
    __table_args__ = (
        Index('ix_core_pagevisit_timestamp', 'timestamp'),
        Index('ix_core_pagevisit_device_type', 'device_type'),
        Index('ix_core_pagevisit_ip_address', 'ip_address'),
    )

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    path: Mapped[str] = mapped_column(String(255))
    content_id: Mapped[Optional[int]] = mapped_column(Integer, nullable=True)
    timestamp: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    ip_address: Mapped[Optional[str]] = mapped_column(
        String(39), nullable=True)
    user_agent: Mapped[Optional[str]] = mapped_column(Text, nullable=True)
    referrer: Mapped[Optional[str]] = mapped_column(String(500), nullable=True)
    method: Mapped[str] = mapped_column(String(10))
    device_type: Mapped[str] = mapped_column(String(50), default='unknown')
    language: Mapped[Optional[str]] = mapped_column(
        String(10), nullable=True, default='en'
    )
    browser: Mapped[Optional[str]] = mapped_column(String(50), nullable=True)
    os: Mapped[Optional[str]] = mapped_column(String(50), nullable=True)
    device_brand: Mapped[Optional[str]] = mapped_column(
        String(50), nullable=True)
    device_model: Mapped[Optional[str]] = mapped_column(
        String(50), nullable=True)
    ga_client_id: Mapped[Optional[str]] = mapped_column(
        String(100), nullable=True)
    ga_session_id: Mapped[Optional[str]] = mapped_column(
        String(100), nullable=True)
    gads_id: Mapped[Optional[str]] = mapped_column(String(100), nullable=True)
    gpi_uid: Mapped[Optional[str]] = mapped_column(String(100), nullable=True)
    user_id: Mapped[Optional[int]] = mapped_column(
        ForeignKey('core_user.id'), nullable=True
    )

    user = relationship('User', lazy='selectin')

    def __str__(self):
        return f'{self.user} visited {self.path} at {self.timestamp}'
