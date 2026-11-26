"""SQLAlchemy storage mixins for Social Auth.

These re-express the ``social_core.storage`` mixins on top of plain
SQLAlchemy. Every classmethod can be called without a Flask application
or request context, because ``social-auth-core`` does exactly that.
"""

from __future__ import annotations

import base64
from typing import Any

from sqlalchemy import func, inspect as sa_inspect, select
from sqlalchemy.exc import IntegrityError
from social_core.exceptions import AuthAlreadyAssociated
from social_core.storage import (
    AssociationMixin,
    BaseStorage,
    CodeMixin,
    NonceMixin,
    PartialMixin,
    UserMixin,
)
from social_core.utils import setting_name

from .db import QuerySet, primary_key_field, primary_key_value, session
from .settings import get_setting_default


def _column(model: type, name: str) -> Any:
    """Return the mapped column named ``name`` of ``model``."""
    return sa_inspect(model).columns[name]


def _active_users_filter() -> dict[str, Any]:
    """Return the filter limiting queries to the users allowed to log in."""
    return get_setting_default(setting_name("ACTIVE_USERS_FILTER"), {"is_active": True})


class FlaskUserMixin(UserMixin):
    """Social Auth association model mixin"""

    @classmethod
    def user_model(cls) -> type:
        """Return the user model the association refers to."""
        raise NotImplementedError

    @classmethod
    def changed(cls, user) -> None:
        user.save()

    def set_extra_data(self, extra_data: dict[str, Any] | None = None) -> None:
        """Persist ``extra_data`` when core reports that it changed."""
        if super().set_extra_data(extra_data):
            self.save()

    @classmethod
    def allowed_to_disconnect(cls, user, backend_name, association_id=None) -> bool:
        query = select(cls).where(cls.user_id == primary_key_value(user))
        if association_id is not None:
            query = query.where(cls.id != association_id)
        else:
            query = query.where(cls.provider != backend_name)

        valid_password = user.has_usable_password() if hasattr(user, "has_usable_password") else True
        return valid_password or QuerySet(query).exists()

    @classmethod
    def disconnect(cls, entry) -> None:
        entry.delete()

    @classmethod
    def username_field(cls) -> str:
        return getattr(cls.user_model(), "USERNAME_FIELD", "username")

    @classmethod
    def user_exists(cls, *args, **kwargs) -> bool:
        """Return True/False if a User instance exists with the given arguments."""
        if "username" in kwargs:
            kwargs[cls.username_field()] = kwargs.pop("username")
        return cls.filter_users(*args, **kwargs).exists()

    @classmethod
    def get_username(cls, user):
        return getattr(user, cls.username_field(), None)

    @classmethod
    def create_user(cls, *args, **kwargs):
        username_field = cls.username_field()
        model = cls.user_model()
        if "username" in kwargs:
            if username_field not in kwargs:
                kwargs[username_field] = kwargs.pop("username")
            elif "username" not in sa_inspect(model).columns:
                # The configured username field is not "username", so the
                # redundant keyword has to be dropped.
                kwargs.pop("username")

        # If the create fails below due to an IntegrityError, ensure that the
        # session stays usable by rolling back the failed statement.
        try:
            return model.create_user(*args, **kwargs)
        except IntegrityError as exc:
            session.rollback()
            raise AuthAlreadyAssociated(None) from exc

    @classmethod
    def filter_users(cls, *args, **kwargs) -> QuerySet:
        model = cls.user_model()
        return QuerySet(select(model).filter_by(**kwargs))

    @classmethod
    def filter_active_users(cls, *args, **kwargs) -> QuerySet:
        return cls.filter_users(*args, **{**kwargs, **_active_users_filter()})

    @classmethod
    def get_user(cls, pk=None, **kwargs):
        if pk:
            model = cls.user_model()
            kwargs = {primary_key_field(model): pk}
        users = cls.filter_active_users(**kwargs)
        if len(users) != 1:
            return None
        return users[0]

    @classmethod
    def get_users_by_email(cls, email) -> QuerySet:
        model = cls.user_model()
        email_field = getattr(model, "EMAIL_FIELD", "email")
        query = (
            select(model)
            .where(func.lower(_column(model, email_field)) == email.lower())
            .filter_by(**_active_users_filter())
        )
        return QuerySet(query)

    @classmethod
    def get_social_auth(cls, provider, uid):
        if not isinstance(uid, str):
            uid = str(uid)
        return session.scalars(select(cls).where(cls.provider == provider, cls.uid == uid)).first()

    @classmethod
    def get_social_auth_for_user(cls, user, provider=None, id=None) -> QuerySet:  # noqa: A002
        query = select(cls).where(cls.user_id == primary_key_value(user))
        if provider:
            query = query.where(cls.provider == provider)
        if id:
            query = query.where(cls.id == id)
        return QuerySet(query)

    @classmethod
    def create_social_auth(cls, user, uid, provider):
        if not isinstance(uid, str):
            uid = str(uid)
        # If the create fails below due to an IntegrityError, ensure that the
        # session stays usable by rolling back the failed statement.
        try:
            return cls(user=user, uid=uid, provider=provider).save()
        except IntegrityError as exc:
            session.rollback()
            raise AuthAlreadyAssociated(None) from exc


class FlaskNonceMixin(NonceMixin):
    """One use numbers"""

    @classmethod
    def use(cls, server_url, timestamp, salt) -> bool:
        existing = session.scalars(
            select(cls).where(
                cls.server_url == server_url,
                cls.timestamp == timestamp,
                cls.salt == salt,
            )
        ).first()
        if existing is not None:
            return False
        cls(server_url=server_url, timestamp=timestamp, salt=salt).save()
        return True

    @classmethod
    def get(cls, server_url, salt):
        return session.scalars(
            select(cls).where(cls.server_url == server_url, cls.salt == salt)
        ).first()

    @classmethod
    def delete(cls, nonce) -> None:
        nonce.delete()


class FlaskAssociationMixin(AssociationMixin):
    """OpenId account association"""

    @classmethod
    def store(cls, server_url, association) -> None:
        # Don't use get_or_create because issued cannot be null
        assoc = session.scalars(
            select(cls).where(cls.server_url == server_url, cls.handle == association.handle)
        ).first()
        if assoc is None:
            assoc = cls(server_url=server_url, handle=association.handle)

        assoc.secret = base64.encodebytes(association.secret).decode()
        assoc.issued = association.issued
        assoc.lifetime = association.lifetime
        assoc.assoc_type = association.assoc_type
        assoc.save()

    @classmethod
    def get(cls, *args, **kwargs) -> QuerySet:
        return QuerySet(select(cls).filter_by(**kwargs))

    @classmethod
    def remove(cls, ids_to_delete) -> None:
        QuerySet(select(cls).where(cls.id.in_(ids_to_delete))).delete()


class FlaskCodeMixin(CodeMixin):
    @classmethod
    def get_code(cls, code):
        return session.scalars(select(cls).where(cls.code == code)).first()


class FlaskPartialMixin(PartialMixin):
    @classmethod
    def load(cls, token):
        return session.scalars(select(cls).where(cls.token == token)).first()

    @classmethod
    def destroy(cls, token) -> None:
        partial = cls.load(token)
        if partial:
            partial.delete()


class BaseFlaskStorage(BaseStorage):
    user = FlaskUserMixin
    nonce = FlaskNonceMixin
    association = FlaskAssociationMixin
    code = FlaskCodeMixin
    partial = FlaskPartialMixin


__all__ = [
    "BaseFlaskStorage",
    "FlaskAssociationMixin",
    "FlaskCodeMixin",
    "FlaskNonceMixin",
    "FlaskPartialMixin",
    "FlaskUserMixin",
]
