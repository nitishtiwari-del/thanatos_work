"""The messages the users of the site send each other."""
from datetime import datetime, timezone

from app.extensions import db
from core.models.base import Model
from core.models.types import BIGINT
from core.queryset import Manager


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


class MessageManager(Manager):
    """The manager the messages are read through, hiding the deleted ones."""

    def get_queryset(self):
        """Return the messages that nobody deleted."""
        return super().get_queryset().filter(is_delete=False)


class Message(Model):
    """A message a user sent to another user."""

    __tablename__ = 'core_message'

    id = db.Column(BIGINT, primary_key=True, autoincrement=True)
    created_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    sender_id = db.Column(BIGINT, db.ForeignKey('core_user.id'), nullable=True)
    user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'), nullable=True)
    subject = db.Column(db.String(255), nullable=False)
    content = db.Column(db.Text, nullable=False)
    ip = db.Column(db.String(100), nullable=False)
    is_read = db.Column(db.Boolean, nullable=False, default=False)
    is_delete = db.Column(db.Boolean, nullable=False, default=False)
    is_sender_delete = db.Column(db.Boolean, nullable=False, default=False)

    sender = db.relationship('User', foreign_keys=[sender_id])
    user = db.relationship('User', foreign_keys=[user_id])

    objects = MessageManager()

    def __str__(self):
        return self.subject
