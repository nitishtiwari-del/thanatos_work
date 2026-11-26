"""SQLAlchemy storage for Social Auth"""

from __future__ import annotations

import base64
from typing import TYPE_CHECKING, Any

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
from sqlalchemy import delete, func, inspect, select
from sqlalchemy.exc import IntegrityError

from .db import QuerySet, session
from .settings import get_setting_default

if TYPE_CHECKING:
    from sqlalchemy import ColumnElement
    from sqlalchemy.sql.elements import ColumnClause


def model_columns(model: type) -> Any:
    """Return the mapped columns of the given model, keyed by attribute."""
    return inspect(model).columns


def primary_key_column(model: type) -> ColumnClause:
    """Return the primary key column of the given model."""
    return inspect(model).primary_key[0]


def build_criteria(model: type, lookups: dict[str, Any]) -> list[ColumnElement[bool]]:
    """Build equality criteria for the given field lookups.

    The ``pk`` alias is resolved to the primary key column, the remaining
    names are mapped column attributes.
    """
    columns = model_columns(model)
    return [(primary_key_column(model) if name == "pk" else columns[name]) == value for name, value in lookups.items()]


class FlaskUserMixin(UserMixin):
    """Social Auth association storage"""

    @classmethod
    def user_model(cls) -> type:
        """Return the configured user model."""
        raise NotImplementedError

    @classmethod
    def changed(cls, user) -> None:
        session.add(user)
        session.commit()

    def set_extra_data(self, extra_data=None):  # type: ignore[override]
        if super().set_extra_data(extra_data):
            self.save()

    @classmethod
    def allowed_to_disconnect(cls, user, backend_name, association_id=None) -> bool:
        statement = select(cls).where(cls.user_id == user.id)
        if association_id is not None:
            statement = statement.where(primary_key_column(cls) != association_id)
        else:
            statement = statement.where(cls.provider != backend_name)

        valid_password = user.has_usable_password() if hasattr(user, "has_usable_password") else True
        return valid_password or QuerySet(statement).exists()

    @classmethod
    def disconnect(cls, entry) -> None:
        entry.delete()

    @classmethod
    def username_field(cls) -> str:
        return getattr(cls.user_model(), "USERNAME_FIELD", "username")

    @classmethod
    def user_exists(cls, *args, **kwargs) -> bool:
        """
        Return True/False if a User instance exists with the given arguments.
        Arguments are directly passed to filter_users().
        """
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
            elif "username" not in model_columns(model):
                # If username_field is 'email' and there is no field named
                # "username" then latest should be removed from kwargs.
                kwargs.pop("username")

        try:
            return model.create_user(*args, **kwargs)
        except IntegrityError as exc:
            # Leave the session usable for the caller, the pipeline keeps
            # running after an already associated user is reported.
            session.rollback()
            raise AuthAlreadyAssociated(None) from exc

    @classmethod
    def filter_users(cls, *args, **kwargs) -> QuerySet:
        model = cls.user_model()
        return QuerySet(select(model).where(*args, *build_criteria(model, kwargs)))

    @classmethod
    def active_users_filter(cls) -> dict[str, Any]:
        """Return the lookups selecting the active users."""
        return get_setting_default(setting_name("ACTIVE_USERS_FILTER"), {"is_active": True})

    @classmethod
    def filter_active_users(cls, *args, **kwargs) -> QuerySet:
        kwargs.update(cls.active_users_filter())
        return cls.filter_users(*args, **kwargs)

    @classmethod
    def get_user(cls, pk=None, **kwargs):
        if pk:
            kwargs = {"pk": pk}
        users = cls.filter_active_users(**kwargs)
        if len(users) != 1:
            return None
        return users[0]

    @classmethod
    def get_users_by_email(cls, email) -> QuerySet:
        model = cls.user_model()
        email_field = getattr(model, "EMAIL_FIELD", "email")
        column = model_columns(model)[email_field]
        return cls.filter_active_users(func.lower(column) == email.lower())

    @classmethod
    def get_social_auth(cls, provider, uid):
        if not isinstance(uid, str):
            uid = str(uid)
        return QuerySet(select(cls).where(cls.provider == provider, cls.uid == uid)).first()

    @classmethod
    def get_social_auth_for_user(cls, user, provider=None, id=None) -> QuerySet:  # noqa: A002
        statement = select(cls).where(cls.user_id == user.id)

        if provider:
            statement = statement.where(cls.provider == provider)

        if id:
            statement = statement.where(primary_key_column(cls) == id)
        return QuerySet(statement)

    @classmethod
    def create_social_auth(cls, user, uid, provider):
        if not isinstance(uid, str):
            uid = str(uid)
        return cls(user=user, uid=uid, provider=provider).save()


class FlaskNonceMixin(NonceMixin):
    @classmethod
    def use(cls, server_url, timestamp, salt) -> bool:
        statement = select(cls).where(
            cls.server_url == server_url,
            cls.timestamp == timestamp,
            cls.salt == salt,
        )
        if QuerySet(statement).exists():
            return False
        cls(server_url=server_url, timestamp=timestamp, salt=salt).save()
        return True

    @classmethod
    def get(cls, server_url, salt):
        return QuerySet(select(cls).where(cls.server_url == server_url, cls.salt == salt)).first()

    @classmethod
    def delete(cls, nonce) -> None:
        nonce.delete()


class FlaskAssociationMixin(AssociationMixin):
    @classmethod
    def store(cls, server_url, association) -> None:
        # Don't create a second row for a known handle, issued cannot be null
        assoc = QuerySet(select(cls).where(cls.server_url == server_url, cls.handle == association.handle)).first()
        if assoc is None:
            assoc = cls(server_url=server_url, handle=association.handle)

        assoc.secret = base64.encodebytes(association.secret).decode()
        assoc.issued = association.issued
        assoc.lifetime = association.lifetime
        assoc.assoc_type = association.assoc_type
        assoc.save()

    @classmethod
    def get(cls, *args, **kwargs) -> QuerySet:
        return QuerySet(select(cls).where(*args, *build_criteria(cls, kwargs)))

    @classmethod
    def remove(cls, ids_to_delete) -> None:
        session.execute(delete(cls).where(primary_key_column(cls).in_(ids_to_delete)))
        session.commit()


class FlaskCodeMixin(CodeMixin):
    @classmethod
    def get_code(cls, code):
        return QuerySet(select(cls).where(cls.code == code)).first()


class FlaskPartialMixin(PartialMixin):
    @classmethod
    def load(cls, token):
        partial = QuerySet(select(cls).where(cls.token == token)).first()
        if partial is not None:
            # While a pipeline is resumed, social-auth-core puts live objects
            # such as the user and the association back on the loaded data.
            # Detaching the row keeps them in memory, where they belong, and
            # keeps writing explicit through save().
            session.expunge(partial)
        return partial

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
