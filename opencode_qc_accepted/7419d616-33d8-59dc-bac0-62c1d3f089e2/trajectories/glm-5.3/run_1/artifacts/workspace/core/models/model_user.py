"""The user model."""

from __future__ import annotations

import re
import unicodedata
from datetime import datetime
from typing import Optional

from sqlalchemy import Boolean, DateTime, String, Text, select
from sqlalchemy.orm import Mapped, mapped_column

from app import security
from app import settings
from core.models.base import Base, PrimaryKey, utcnow


def slugify(value: str) -> str:
    """Slugify a value the way the retired stack's helper did."""
    value = str(value)
    value = (
        unicodedata.normalize('NFKD', value)
        .encode('ascii', 'ignore')
        .decode('ascii')
    )
    value = re.sub(r'[^\w\s-]', '', value.lower()).strip('-_')
    return re.sub(r'[-\s]+', '-', value)


def avatar_image_file_path(instance, filename: str) -> str:
    f_name, ext = filename.split('.')
    allowed_chars = \
        "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._"
    sanitized_filename = ''.join(c for c in f_name if c in allowed_chars)
    slug = slugify(sanitized_filename)
    file_path = f'{settings.AVATAR_ROOT}{instance.pk}/{slug}.{ext}'
    return file_path


def validate_user(**kwargs):
    for key, value in kwargs.items():
        if not value:
            raise ValueError('Users must have an {} address'.format(value))


class User(Base):
    __tablename__ = 'core_user'

    id: Mapped[int] = mapped_column(PrimaryKey, primary_key=True)
    password: Mapped[str] = mapped_column(String(128))
    last_login: Mapped[Optional[datetime]] = mapped_column(
        DateTime(timezone=True), nullable=True
    )
    is_superuser: Mapped[bool] = mapped_column(Boolean, default=False)
    email: Mapped[str] = mapped_column(String(255), unique=True)
    username: Mapped[str] = mapped_column(String(255), unique=True)
    name: Mapped[str] = mapped_column(String(255), default='')
    surname: Mapped[str] = mapped_column(String(255), default='')
    image: Mapped[Optional[str]] = mapped_column(String(100), nullable=True)
    about_me: Mapped[str] = mapped_column(Text, default='')
    linkedin: Mapped[str] = mapped_column(String(255), default='')
    github: Mapped[str] = mapped_column(String(255), default='')
    is_notification_email: Mapped[bool] = mapped_column(Boolean, default=True)
    is_active: Mapped[bool] = mapped_column(Boolean, default=False)
    is_staff: Mapped[bool] = mapped_column(Boolean, default=False)
    is_ban: Mapped[bool] = mapped_column(Boolean, default=False)
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    slug: Mapped[str] = mapped_column(String(150), unique=True)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=utcnow
    )

    @staticmethod
    def normalize_email(email: str) -> str:
        """Lowercase the domain half of the address."""
        email = email or ''
        if '@' in email:
            local, domain = email.rsplit('@', 1)
            return '%s@%s' % (local, domain.lower())
        return email

    def get_slug(self, session) -> str:
        """A slug unique in the table, the row itself included in the
        search."""
        slug = slugify(self.username.replace('ı', 'i'))
        unique = slug
        number = 1

        while session.scalar(select(User.id).where(User.slug == unique)):
            unique = '{}-{}'.format(slug, number)
            number += 1

        return unique

    def set_password(self, raw_password: str) -> None:
        self.password = security.make_password(raw_password)

    def check_password(self, raw_password: str) -> bool:
        return security.check_password(raw_password, self.password)

    @property
    def is_authenticated(self) -> bool:
        """Every stored account is authenticated, as the retired stack said."""
        return True

    @property
    def is_anonymous(self) -> bool:
        """No stored account is anonymous."""
        return False

    def save(self, session) -> 'User':
        """Persist the row, applying the defaults the model sets."""
        if not self.username:
            self.username = self.email.split('@')[0]
        self.updated_at = utcnow()
        self.slug = self.get_slug(session)
        return super().save(session)

    @property
    def image_url(self):
        image_url = None
        if self.image:
            image_url = self.image.replace(settings.APLICATION_NAME, '')
        return image_url


class UserManager:
    """The manager accounts are created through."""

    def __init__(self, model=User):
        self.model = model

    def create_user(self, session, email: str, password: str = None,
                    **extra_fields) -> User:
        validate_user(email=email)
        user = self.model(email=User.normalize_email(email), **extra_fields)
        user.set_password(password)
        user.save(session)
        return user

    def create_superuser(self, session, email: str, password: str) -> User:
        user = self.create_user(session, email, password)

        user.is_active = True
        user.is_staff = True
        user.is_superuser = True
        user.save(session)

        return user


User.objects = UserManager()
