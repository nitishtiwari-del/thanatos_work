"""The sliders of the front page."""
from datetime import datetime, timezone

from app.extensions import db
from core.models.base import Model
from core.models.types import BIGINT


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


class Slider(Model):
    """A slider of the front page."""

    __tablename__ = 'core_slider'

    id = db.Column(BIGINT, primary_key=True, autoincrement=True)
    created_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    updated_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    title = db.Column(db.String(255), unique=True, nullable=False)
    description = db.Column(db.Text, nullable=True)
    link = db.Column(db.String(255), nullable=True)
    image = db.Column(db.String(255), nullable=True)
    user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'), nullable=True)
    is_active = db.Column(db.Boolean, nullable=False, default=False)
    is_approval = db.Column(db.Boolean, nullable=False, default=False)
    approval_user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'), nullable=True)
    is_delete = db.Column(db.Boolean, nullable=False, default=False)

    user = db.relationship('User', foreign_keys=[user_id])
    approval_user = db.relationship('User', foreign_keys=[approval_user_id])

    def __str__(self):
        return self.title

    @property
    def image_url(self):
        """Return the url of the image of the slider."""
        if not self.image:
            return None
        return self.image
