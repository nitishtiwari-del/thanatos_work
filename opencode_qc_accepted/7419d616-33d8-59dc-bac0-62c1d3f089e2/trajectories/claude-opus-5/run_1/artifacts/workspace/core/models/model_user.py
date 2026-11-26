from datetime import datetime
from typing import Any

from sqlalchemy import Boolean, DateTime, String, Text, select
from sqlalchemy.orm import Mapped, Session, mapped_column

from app import security, settings
from app.utils import now, slugify

from .base import BLANK, NOT_EDITABLE, PK_TYPE, CoreModel


def avatar_image_file_path(instance: Any, filename: str) -> str:
    f_name, ext = filename.split('.')
    allowed_chars = \
        "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._"
    sanitized_filename = ''.join(c for c in f_name if c in allowed_chars)
    slug = slugify(sanitized_filename)
    file_path = f'{settings.AVATAR_ROOT}{instance.pk}/{slug}.{ext}'
    return file_path


def validate_user(**kwargs: Any) -> None:
    for key, value in kwargs.items():
        if not value:
            raise ValueError('Users must have an {} address'.format(value))


class User(CoreModel):
    """An account."""

    __tablename__ = 'core_user'

    id: Mapped[int] = mapped_column(PK_TYPE, primary_key=True,
                                    autoincrement=True)
    password: Mapped[str] = mapped_column(String(128))
    last_login: Mapped[datetime | None] = mapped_column(
        DateTime(timezone=True), nullable=True, info=BLANK)
    is_superuser: Mapped[bool] = mapped_column(Boolean, default=False)
    email: Mapped[str] = mapped_column(String(255), unique=True,
                                       info={'email': True})
    username: Mapped[str] = mapped_column(String(255), unique=True)
    name: Mapped[str] = mapped_column(String(255), default='', info=BLANK)
    surname: Mapped[str] = mapped_column(String(255), default='',
                                         info=BLANK)
    image: Mapped[str | None] = mapped_column(
        String(100), nullable=True,
        info={**BLANK, 'image': True, 'upload_to': avatar_image_file_path})
    about_me: Mapped[str] = mapped_column(Text, default='', info=BLANK)
    linkedin: Mapped[str] = mapped_column(String(255), default='',
                                          info=BLANK)
    github: Mapped[str] = mapped_column(String(255), default='', info=BLANK)
    is_notification_email: Mapped[bool] = mapped_column(Boolean, default=True)
    is_active: Mapped[bool] = mapped_column(Boolean, default=False)
    is_staff: Mapped[bool] = mapped_column(Boolean, default=False)
    is_ban: Mapped[bool] = mapped_column(Boolean, default=False)
    is_delete: Mapped[bool] = mapped_column(Boolean, default=False)
    slug: Mapped[str] = mapped_column(String(150), unique=True,
                                      info=NOT_EDITABLE)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=now, info=NOT_EDITABLE)
    updated_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), default=now)

    USERNAME_FIELD = 'email'

    is_anonymous = False
    is_authenticated = True

    @staticmethod
    def normalize_email(email: str) -> str:
        """Lower-case the domain half of an address."""
        email = email or ''
        try:
            email_name, domain_part = email.strip().rsplit('@', 1)
        except ValueError:
            return email
        return '@'.join([email_name, domain_part.lower()])

    @classmethod
    def create_user(cls, session: Session, email: str,
                    password: str | None = None,
                    **extra_fields: Any) -> 'User':
        """Create an account the way the retired manager did."""
        validate_user(email=email)
        user = cls(email=cls.normalize_email(email), **extra_fields)
        user.set_password(password)
        return user.save(session)

    @classmethod
    def create_superuser(cls, session: Session, email: str,
                         password: str) -> 'User':
        """Create an account that may do everything."""
        user = cls.create_user(session, email, password)
        user.is_active = True
        user.is_staff = True
        user.is_superuser = True
        return user.save(session)

    def set_password(self, raw_password: str | None) -> None:
        self.password = security.make_password(raw_password)

    def check_password(self, raw_password: str | None) -> bool:
        return security.check_password(raw_password, self.password)

    def get_slug(self, session: Session) -> str:
        slug = slugify(self.username.replace('ı', 'i'))
        unique = slug
        number = 1

        while session.scalars(
                select(User.id).where(User.slug == unique)).first():
            unique = '{}-{}'.format(slug, number)
            number += 1

        return unique

    def save(self, session: Session) -> 'User':
        if not self.username:
            self.username = self.email.split('@')[0]
        self.updated_at = now()
        self.slug = self.get_slug(session)

        session.add(self)
        session.commit()

        return self

    @property
    def image_url(self) -> str | None:
        image_url = None
        if self.image:
            image_url = f'/{self.image}'.replace(settings.APLICATION_NAME, '')
        return image_url

    def __str__(self) -> str:
        return self.email


class AnonymousUser:
    """The caller of a request that carries no credentials."""

    id = None
    pk = None
    username = ''
    email = ''
    is_staff = False
    is_superuser = False
    is_active = False
    is_anonymous = True
    is_authenticated = False

    def __str__(self) -> str:
        return 'AnonymousUser'
