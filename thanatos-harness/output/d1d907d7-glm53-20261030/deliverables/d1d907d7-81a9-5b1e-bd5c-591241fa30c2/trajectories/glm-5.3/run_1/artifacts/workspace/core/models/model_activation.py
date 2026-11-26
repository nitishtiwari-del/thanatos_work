"""The codes the accounts of the users are activated with."""
import uuid
from datetime import datetime, timedelta, timezone

from app.extensions import db
from core.models.base import Model
from core.models.types import BIGINT


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


class ActivationCode(Model):
    """A code a user activates its account with."""

    __tablename__ = 'core_activationcode'

    id = db.Column(BIGINT, primary_key=True, autoincrement=True)
    code = db.Column(db.String(36), nullable=False,
                     default=lambda: str(uuid.uuid4()))
    created_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    expires_at = db.Column(db.DateTime, nullable=False)
    is_used = db.Column(db.Boolean, nullable=False, default=False)
    user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'),
                        nullable=False)

    user = db.relationship('User', foreign_keys=[user_id])

    def save(self, commit=True):
        if not self.expires_at:
            self.expires_at = utcnow() + timedelta(hours=24)
        return super().save(commit=commit)

    @property
    def is_expired(self):
        """Return whether the code is past its time."""
        return utcnow() > self.expires_at

    @classmethod
    def create_activation_code(cls, user):
        """Mark the old codes of ``user`` used and hand it a new one."""
        cls.objects.filter(user=user, is_used=False).update(is_used=True)
        return cls.objects.create(user=user)
