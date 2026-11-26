"""The visits of the pages of the site."""
from datetime import datetime, timezone

from app.extensions import db
from core.models.base import Model
from core.models.types import BIGINT


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


class PageVisit(Model):
    """A visit of a page of the site."""

    __tablename__ = 'core_pagevisit'

    METHOD_CHOICES = [
        ('GET', 'GET'), ('POST', 'POST'), ('PUT', 'PUT'),
        ('DELETE', 'DELETE'), ('PATCH', 'PATCH'),
    ]
    DEVICE_TYPE_CHOICES = [
        ('mobile', 'mobile'), ('tablet', 'tablet'), ('desktop', 'desktop'),
    ]

    id = db.Column(BIGINT, primary_key=True, autoincrement=True)
    user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'), nullable=True)
    path = db.Column(db.String(255), nullable=False)
    content_id = db.Column(db.Integer, nullable=True)
    timestamp = db.Column(db.DateTime, nullable=False, default=utcnow)
    ip_address = db.Column(db.String(39), nullable=True)
    user_agent = db.Column(db.Text, nullable=True)
    referrer = db.Column(db.String(500), nullable=True)
    method = db.Column(db.String(10), nullable=False)
    device_type = db.Column(db.String(50), nullable=False, default='unknown')
    language = db.Column(db.String(10), nullable=True, default='en')
    browser = db.Column(db.String(50), nullable=True)
    os = db.Column(db.String(50), nullable=True)
    device_brand = db.Column(db.String(50), nullable=True)
    device_model = db.Column(db.String(50), nullable=True)
    ga_client_id = db.Column(db.String(100), nullable=True)
    ga_session_id = db.Column(db.String(100), nullable=True)
    gads_id = db.Column(db.String(100), nullable=True)
    gpi_uid = db.Column(db.String(100), nullable=True)

    user = db.relationship('User', foreign_keys=[user_id])

    def __str__(self):
        return '{} visited {} at {}'.format(self.user, self.path, self.timestamp)
