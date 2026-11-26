"""SQLAlchemy models for Social Auth"""

from __future__ import annotations

from datetime import datetime
from typing import Any

from sqlalchemy import (
    Boolean,
    CheckConstraint,
    ForeignKey,
    Integer,
    JSON,
    SmallInteger,
    String,
    UniqueConstraint,
    inspect as sa_inspect,
    select,
)
from sqlalchemy.exc import IntegrityError
from sqlalchemy.ext.mutable import MutableDict
from sqlalchemy.orm import Mapped, mapped_column, relationship
from social_core.utils import module_member, setting_name

from .db import Base, SaveMixin, session, utcnow
from .settings import get_setting_default
from .storage import (
    BaseFlaskStorage,
    FlaskAssociationMixin,
    FlaskCodeMixin,
    FlaskNonceMixin,
    FlaskPartialMixin,
    FlaskUserMixin,
)

# Column lengths are read at module level, like the Django binding does, so
# the resulting schema is known before any application exists.
UID_LENGTH = get_setting_default(setting_name("UID_LENGTH"), 255)
EMAIL_LENGTH = get_setting_default(setting_name("EMAIL_LENGTH"), 254)
USERNAME_LENGTH = get_setting_default(setting_name("USERNAME_LENGTH"), 150)
NONCE_SERVER_URL_LENGTH = get_setting_default(setting_name("NONCE_SERVER_URL_LENGTH"), 255)
ASSOCIATION_SERVER_URL_LENGTH = get_setting_default(setting_name("ASSOCIATION_SERVER_URL_LENGTH"), 255)
ASSOCIATION_HANDLE_LENGTH = get_setting_default(setting_name("ASSOCIATION_HANDLE_LENGTH"), 255)


class User(Base, SaveMixin):
    """The default user model, used when none is configured."""

    __tablename__ = "social_auth_user"

    USERNAME_FIELD = "username"
    EMAIL_FIELD = "email"

    id: Mapped[int] = mapped_column(Integer, primary_key=True)
    username: Mapped[str] = mapped_column(String(USERNAME_LENGTH), unique=True, default="")
    email: Mapped[str] = mapped_column(String(EMAIL_LENGTH), default="")
    password: Mapped[str] = mapped_column(String(128), default="")
    is_active: Mapped[bool] = mapped_column(Boolean, default=True)
    first_name: Mapped[str] = mapped_column(String(150), default="")
    last_name: Mapped[str] = mapped_column(String(150), default="")

    social_auth: Mapped[list[UserSocialAuth]] = relationship(back_populates="user")

    def __str__(self) -> str:
        return self.username

    @property
    def is_authenticated(self) -> bool:
        return True

    def has_usable_password(self) -> bool:
        return bool(self.password)

    @classmethod
    def create_user(cls, username, email=None, password=None, **extra_fields) -> User:
        fields = {"username": username, "email": email or "", "password": password or ""}
        columns = cls.__table__.columns
        for name, value in extra_fields.items():
            if name not in columns:
                msg = f"{cls.__name__}() got unexpected keyword arguments: {name}"
                raise TypeError(msg)
            fields[name] = value
        return cls(**fields).save()


class AbstractUserSocialAuth(Base, SaveMixin, FlaskUserMixin):
    """Abstract Social Auth association model"""

    __abstract__ = True

    id: Mapped[int] = mapped_column(Integer, primary_key=True)
    user_id: Mapped[int] = mapped_column(ForeignKey("social_auth_user.id", ondelete="CASCADE"))
    provider: Mapped[str] = mapped_column(String(32), default="")
    uid: Mapped[str] = mapped_column(String(UID_LENGTH), index=True, default="")
    extra_data: Mapped[dict[str, Any]] = mapped_column(MutableDict.as_mutable(JSON), default=dict)
    created: Mapped[datetime] = mapped_column(default=utcnow)
    modified: Mapped[datetime] = mapped_column(default=utcnow, onupdate=utcnow)

    def __str__(self) -> str:
        return str(self.user)

    @classmethod
    def get_social_auth(cls, provider, uid):
        if not isinstance(uid, str):
            uid = str(uid)
        for social in session.scalars(
            select(cls).where(cls.provider == provider, cls.uid == uid)
        ):
            # We need to compare to filter out case-insensitive lookups in
            # some databases (MySQL/MariaDB)
            if social.uid == uid:
                return social
        return None

    @classmethod
    def username_max_length(cls) -> int:
        username_field = cls.username_field()
        column = sa_inspect(cls.user_model()).columns[username_field]
        return getattr(column.type, "length", None)

    @classmethod
    def user_model(cls) -> type:
        user_model = get_setting_default(setting_name("USER_MODEL"), None)
        if user_model is None:
            return User
        return module_member(user_model)


class UserSocialAuth(AbstractUserSocialAuth):
    """Social Auth association model"""

    __tablename__ = "social_auth_usersocialauth"
    __table_args__ = (
        UniqueConstraint("provider", "uid"),
        CheckConstraint("uid <> ''", name="user_social_auth_uid_required"),
    )

    user: Mapped[User] = relationship(back_populates="social_auth")


class Nonce(Base, SaveMixin, FlaskNonceMixin):
    """One use numbers"""

    __tablename__ = "social_auth_nonce"
    __table_args__ = (UniqueConstraint("server_url", "timestamp", "salt"),)

    id: Mapped[int] = mapped_column(Integer, primary_key=True)
    server_url: Mapped[str] = mapped_column(String(NONCE_SERVER_URL_LENGTH), default="")
    timestamp: Mapped[int] = mapped_column(Integer)
    salt: Mapped[str] = mapped_column(String(65), default="")


class Association(Base, SaveMixin, FlaskAssociationMixin):
    """OpenId account association"""

    __tablename__ = "social_auth_association"
    __table_args__ = (UniqueConstraint("server_url", "handle"),)

    id: Mapped[int] = mapped_column(Integer, primary_key=True)
    server_url: Mapped[str] = mapped_column(String(ASSOCIATION_SERVER_URL_LENGTH), default="")
    handle: Mapped[str] = mapped_column(String(ASSOCIATION_HANDLE_LENGTH), default="")
    secret: Mapped[str] = mapped_column(String(255), default="")  # Stored base64 encoded
    issued: Mapped[int] = mapped_column(Integer)
    lifetime: Mapped[int] = mapped_column(Integer)
    assoc_type: Mapped[str] = mapped_column(String(64), default="")


class Code(Base, SaveMixin, FlaskCodeMixin):
    __tablename__ = "social_auth_code"
    __table_args__ = (UniqueConstraint("email", "code"),)

    id: Mapped[int] = mapped_column(Integer, primary_key=True)
    email: Mapped[str] = mapped_column(String(EMAIL_LENGTH), default="")
    code: Mapped[str] = mapped_column(String(32), index=True, default="")
    verified: Mapped[bool] = mapped_column(Boolean, default=False)
    timestamp: Mapped[datetime] = mapped_column(default=utcnow, index=True)


class Partial(Base, SaveMixin, FlaskPartialMixin):
    __tablename__ = "social_auth_partial"

    id: Mapped[int] = mapped_column(Integer, primary_key=True)
    token: Mapped[str] = mapped_column(String(32), index=True, default="")
    next_step: Mapped[int] = mapped_column(SmallInteger, default=0)
    backend: Mapped[str] = mapped_column(String(32), default="")
    data: Mapped[dict[str, Any]] = mapped_column(MutableDict.as_mutable(JSON), default=dict)
    timestamp: Mapped[datetime] = mapped_column(default=utcnow, index=True)


class FlaskStorage(BaseFlaskStorage):
    user = UserSocialAuth
    nonce = Nonce
    association = Association
    code = Code
    partial = Partial

    @classmethod
    def is_integrity_error(cls, exception) -> bool:
        return exception.__class__ is IntegrityError


__all__ = [
    "AbstractUserSocialAuth",
    "Association",
    "Code",
    "FlaskStorage",
    "Nonce",
    "Partial",
    "User",
    "UserSocialAuth",
]
