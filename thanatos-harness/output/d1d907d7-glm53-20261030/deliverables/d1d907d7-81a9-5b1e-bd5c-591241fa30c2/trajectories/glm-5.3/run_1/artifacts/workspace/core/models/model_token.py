"""The authentication tokens of the API."""
from datetime import datetime, timezone

from app.extensions import db
from core.hashers import get_random_string
from core.models.base import Model
from core.models.types import BIGINT


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


class Token(Model):
    """A token a user authenticates its requests with."""

    __tablename__ = 'authtoken_token'

    key = db.Column(db.String(40), primary_key=True)
    created = db.Column(db.DateTime, default=utcnow, nullable=True)
    user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'),
                        unique=True, nullable=False)
    user = db.relationship('User', backref='auth_token', uselist=False)

    @classmethod
    def generate_key(cls):
        """Return the key of a new token."""
        return get_random_string(40, 'abcdefghijklmnopqrstuvwxyz0123456789')

    @classmethod
    def get_or_create(cls, user):
        """Return the token of ``user``, creating it when it has none."""
        token = cls.objects.filter(user=user).first()
        if token is not None:
            return token, False

        token = cls(user=user, key=cls.generate_key())
        token.save()
        return token, True

    def save(self, commit=True):
        if not self.key:
            self.key = self.generate_key()
        return super().save(commit=commit)

    def __str__(self):
        return self.key
